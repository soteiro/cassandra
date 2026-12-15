-- Reversión de 000039_crm_encryption_schema_and_events.
-- Los eventos sanitizados no se pueden reconstruir, y las columnas solo vuelven a VARCHAR
-- si los datos actuales caben en los límites originales (no si hay ciphertexts almacenados).

DROP TRIGGER IF EXISTS eventos_persona ON persona;
CREATE TRIGGER eventos_persona AFTER INSERT OR UPDATE ON persona
    FOR EACH ROW EXECUTE FUNCTION registrar_evento('persona', 'informacion');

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
    IF TG_OP = 'INSERT' THEN
        v_accion := 'creado';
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

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM persona
        WHERE char_length(nombre) > 100
           OR char_length(COALESCE(alias, '')) > 100
           OR char_length(COALESCE(entorno, '')) > 200
    ) THEN
        ALTER TABLE persona
            ALTER COLUMN nombre TYPE VARCHAR(100),
            ALTER COLUMN alias TYPE VARCHAR(100),
            ALTER COLUMN entorno TYPE VARCHAR(200);
    END IF;
END;
$$;
