-- Evolucionar CRM (persona e interacciones) para operación comercial y seguimiento (#503).
-- Campos sensibles de persona se almacenan en TEXT cifrados desde backend (AES-256-GCM)
-- y quedan marcados como privados en el trigger eventos_persona.

-- 1. Nuevas columnas en persona
ALTER TABLE persona
    ADD COLUMN organizacion TEXT,
    ADD COLUMN cargo TEXT,
    ADD COLUMN email TEXT,
    ADD COLUMN telefono TEXT,
    ADD COLUMN enlace TEXT,
    ADD COLUMN tipo_relacion VARCHAR(30) NOT NULL DEFAULT 'prospecto',
    ADD COLUMN origen VARCHAR(60) NOT NULL DEFAULT '',
    ADD COLUMN proximo_seguimiento_fecha DATE,
    ADD COLUMN proximo_seguimiento_nota TEXT;

ALTER TABLE persona
    ADD CONSTRAINT persona_tipo_relacion_check
        CHECK (tipo_relacion IN ('prospecto', 'cliente', 'aliado', 'ex_cliente', 'inactivo'));

CREATE INDEX idx_persona_seguimiento
    ON persona (user_id, proximo_seguimiento_fecha)
    WHERE eliminado = false AND es_yo = false AND proximo_seguimiento_fecha IS NOT NULL;

CREATE INDEX idx_persona_tipo_relacion
    ON persona (user_id, tipo_relacion)
    WHERE eliminado = false AND es_yo = false;

-- 2. Actualizar trigger de eventos de persona para proteger todos los campos cifrados
DROP TRIGGER IF EXISTS eventos_persona ON persona;
CREATE TRIGGER eventos_persona AFTER INSERT OR UPDATE ON persona
    FOR EACH ROW EXECUTE FUNCTION registrar_evento(
        'persona',
        'nombre,alias,entorno,informacion,organizacion,cargo,email,telefono,enlace,proximo_seguimiento_nota'
    );

-- 3. Nuevas columnas en interacciones (canal/tipo y fecha real editable)
ALTER TABLE interacciones
    ADD COLUMN tipo VARCHAR(30) NOT NULL DEFAULT 'otro',
    ADD COLUMN fecha_interaccion TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP;

ALTER TABLE interacciones
    ADD CONSTRAINT interacciones_tipo_check
        CHECK (tipo IN ('call', 'reunion', 'whatsapp', 'email', 'propuesta', 'otro'));

-- Backfill silencioso: para registros históricos la fecha de interacción coincide con su fecha_creacion.
DO $$
BEGIN
    PERFORM set_config('cassandra.omitir_eventos', '1', true);
    UPDATE interacciones
    SET fecha_interaccion = fecha_creacion;
END;
$$;

CREATE INDEX idx_interacciones_persona_fecha
    ON interacciones (user_id, persona_id, fecha_interaccion DESC)
    WHERE eliminado = false;
