-- Preparar el esquema del CRM para cifrado autenticado en backend (#154) y evitar
-- que el registro de eventos almacene campos protegidos de persona en claro.

-- 1. Ampliar columnas protegidas de persona para alojar el formato versionado
--    enc:v1:<key_id>:<payload> sin reducir los límites funcionales (100/100/200 en Go).
ALTER TABLE persona
    ALTER COLUMN nombre TYPE TEXT,
    ALTER COLUMN alias TYPE TEXT,
    ALTER COLUMN entorno TYPE TEXT;

-- 2. Permitir omitir el trigger de eventos en una transacción controlada (migraciones
--    de reescritura/cifrado de datos existentes) usando SET LOCAL cassandra.omitir_eventos = '1'.
CREATE OR REPLACE FUNCTION registrar_evento() RETURNS trigger
LANGUAGE plpgsql AS $$
DECLARE
    v_entidad   text   := TG_ARGV[0];
    v_privados  text[] := string_to_array(COALESCE(TG_ARGV[1], ''), ',');
    v_ignorados text[] := ARRAY['id', 'user_id', 'fecha_creacion', 'fecha_actualizacion'];
    v_nuevo     jsonb  := to_jsonb(NEW);
    v_viejo     jsonb;
    v_cambios   jsonb  := '{}';
    v_accion    text;
    k           text;
BEGIN
    IF COALESCE(NULLIF(current_setting('cassandra.omitir_eventos', true), ''), '0') = '1' THEN
        RETURN NULL;
    END IF;

    IF TG_OP = 'INSERT' THEN
        v_accion := 'creado';
        -- Valores iniciales de los campos no privados (p. ej. el estado con que nació).
        FOR k IN SELECT jsonb_object_keys(v_nuevo) LOOP
            CONTINUE WHEN k = ANY (v_ignorados) OR k = ANY (v_privados) OR k = 'eliminado'
                OR jsonb_typeof(v_nuevo -> k) = 'null';
            v_cambios := v_cambios || jsonb_build_object(k, jsonb_build_object('despues', v_nuevo -> k));
        END LOOP;
    ELSE
        v_viejo := to_jsonb(OLD);
        FOR k IN SELECT jsonb_object_keys(v_nuevo) LOOP
            CONTINUE WHEN k = ANY (v_ignorados) OR (v_viejo -> k) IS NOT DISTINCT FROM (v_nuevo -> k);
            IF k = ANY (v_privados) THEN
                v_cambios := v_cambios || jsonb_build_object(k, jsonb_build_object('modificado', true));
            ELSE
                v_cambios := v_cambios || jsonb_build_object(k,
                    jsonb_build_object('antes', v_viejo -> k, 'despues', v_nuevo -> k));
            END IF;
        END LOOP;
        -- Los repositorios actualizan con COALESCE: un PUT sin cambios reales no es un evento.
        IF v_cambios = '{}' THEN
            RETURN NULL;
        END IF;
        v_accion := CASE
            WHEN v_cambios ? 'eliminado' AND COALESCE((v_nuevo ->> 'eliminado')::boolean, false) THEN 'eliminado'
            WHEN v_cambios ? 'eliminado' THEN 'restaurado'
            ELSE 'modificado'
        END;
    END IF;

    INSERT INTO eventos (user_id, entidad, entidad_id, proyecto_id, accion, cambios, origen)
    VALUES (
        (v_nuevo ->> 'user_id')::int,
        v_entidad,
        (v_nuevo ->> 'id')::int,
        CASE WHEN v_entidad = 'proyecto' THEN (v_nuevo ->> 'id')::int ELSE (v_nuevo ->> 'proyecto_id')::int END,
        v_accion,
        v_cambios,
        COALESCE(NULLIF(current_setting('cassandra.origen', true), ''), 'app')
    );
    RETURN NULL;
END;
$$;

-- 3. Marcar todos los campos protegidos de persona como privados en el trigger de eventos.
DROP TRIGGER IF EXISTS eventos_persona ON persona;
CREATE TRIGGER eventos_persona AFTER INSERT OR UPDATE ON persona
    FOR EACH ROW EXECUTE FUNCTION registrar_evento('persona', 'nombre,alias,entorno,informacion');

-- 4. Sanitizar eventos históricos de persona que contenían nombre, alias o entorno en claro.
UPDATE eventos
SET cambios = CASE
    WHEN accion = 'creado' THEN cambios - 'nombre' - 'alias' - 'entorno' - 'informacion'
    ELSE (cambios - 'nombre' - 'alias' - 'entorno' - 'informacion')
         || CASE WHEN cambios ? 'nombre'      THEN '{"nombre":{"modificado":true}}'::jsonb ELSE '{}'::jsonb END
         || CASE WHEN cambios ? 'alias'       THEN '{"alias":{"modificado":true}}'::jsonb ELSE '{}'::jsonb END
         || CASE WHEN cambios ? 'entorno'     THEN '{"entorno":{"modificado":true}}'::jsonb ELSE '{}'::jsonb END
         || CASE WHEN cambios ? 'informacion' THEN '{"informacion":{"modificado":true}}'::jsonb ELSE '{}'::jsonb END
END
WHERE entidad = 'persona'
  AND (cambios ?| ARRAY['nombre', 'alias', 'entorno', 'informacion']);
