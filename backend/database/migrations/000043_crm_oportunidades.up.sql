-- Crear tabla oportunidades del CRM comercial con soporte de cifrado en campos sensibles
-- y registro estructurado de motivos/aprendizajes de cierre (#504).

CREATE TABLE oportunidades (
    id                        SERIAL PRIMARY KEY,
    user_id                   INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    persona_id                INT NOT NULL REFERENCES persona(id) ON DELETE CASCADE,
    proyecto_id               INT REFERENCES proyectos(id) ON DELETE SET NULL,
    titulo                    TEXT NOT NULL,
    etapa                     VARCHAR(30) NOT NULL DEFAULT 'exploracion',
    monto_estimado            INT NOT NULL DEFAULT 0,
    origen                    VARCHAR(60) NOT NULL DEFAULT '',
    proximo_seguimiento_fecha DATE,
    proximo_seguimiento_nota  TEXT,
    motivo_cierre             VARCHAR(40) NOT NULL DEFAULT '',
    aprendizaje_cierre        TEXT,
    notas                     TEXT,
    fecha_inicio              DATE NOT NULL DEFAULT CURRENT_DATE,
    fecha_propuesta           DATE,
    fecha_cierre              DATE,
    fecha_etapa               TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    fecha_creacion            TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    fecha_actualizacion       TIMESTAMPTZ,
    eliminado                 BOOLEAN NOT NULL DEFAULT false,
    CONSTRAINT oportunidades_etapa_check CHECK (
        etapa IN ('exploracion', 'propuesta_enviada', 'negociacion', 'ganada', 'perdida', 'descartada')
    ),
    CONSTRAINT oportunidades_monto_check CHECK (monto_estimado >= 0),
    CONSTRAINT oportunidades_motivo_cierre_check CHECK (
        motivo_cierre IN (
            '', 'sin_seguimiento', 'tarde_en_cotizar', 'precio', 'alcance',
            'eligieron_otro', 'mal_fit', 'timing', 'valor_propuesta',
            'confianza_referido', 'otro'
        )
    )
);

CREATE INDEX idx_oportunidades_user_etapa
    ON oportunidades (user_id, etapa)
    WHERE eliminado = false;

CREATE INDEX idx_oportunidades_user_persona
    ON oportunidades (user_id, persona_id)
    WHERE eliminado = false;

CREATE INDEX idx_oportunidades_seguimiento
    ON oportunidades (user_id, proximo_seguimiento_fecha)
    WHERE eliminado = false AND proximo_seguimiento_fecha IS NOT NULL;

CREATE INDEX idx_oportunidades_user_proyecto
    ON oportunidades (user_id, proyecto_id)
    WHERE eliminado = false AND proyecto_id IS NOT NULL;

-- Mantener eventos.proyecto_id en NULL para oportunidad (igual que plantilla_finanzas)
-- para no contaminar la pestaña de Actividad ni ultima_actividad del proyecto vinculado.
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
            WHEN v_entidad IN ('plantilla_finanzas', 'oportunidad') THEN NULL
            ELSE (v_nuevo ->> 'proyecto_id')::int
        END,
        v_accion,
        v_cambios,
        COALESCE(NULLIF(current_setting('cassandra.origen', true), ''), 'app')
    );
    RETURN NULL;
END;
$$;

CREATE TRIGGER eventos_oportunidades AFTER INSERT OR UPDATE ON oportunidades
    FOR EACH ROW EXECUTE FUNCTION registrar_evento(
        'oportunidad',
        'titulo,proximo_seguimiento_nota,aprendizaje_cierre,notas'
    );
