-- Vínculo opcional de movimientos de plantilla financiera con proyectos padre
-- para cruzar tiempo estimado con revenue en /analiticas.
ALTER TABLE finanzas_plantilla
    ADD COLUMN IF NOT EXISTS proyecto_id INT REFERENCES proyectos(id) ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS idx_finanzas_plantilla_user_proyecto
    ON finanzas_plantilla (user_id, proyecto_id)
    WHERE proyecto_id IS NOT NULL AND eliminado = false;

-- Mantener eventos.proyecto_id en NULL para plantilla_finanzas: evita contaminar
-- la pestaña de Actividad del proyecto y su ultima_actividad con movimientos o
-- clonaciones de presupuesto mensual.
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
        CASE
            WHEN v_entidad = 'proyecto' THEN (v_nuevo ->> 'id')::int
            WHEN v_entidad = 'plantilla_finanzas' THEN NULL
            ELSE (v_nuevo ->> 'proyecto_id')::int
        END,
        v_accion,
        v_cambios,
        COALESCE(NULLIF(current_setting('cassandra.origen', true), ''), 'app')
    );
    RETURN NULL;
END;
$$;
