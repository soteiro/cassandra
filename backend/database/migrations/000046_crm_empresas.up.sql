-- Tabla dedicada de empresas del CRM con cifrado en columna nombre y vínculo opcional desde persona (#511).

CREATE TABLE empresas (
    id                  SERIAL PRIMARY KEY,
    user_id             INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    nombre              TEXT NOT NULL,
    fecha_creacion      TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    fecha_actualizacion TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    eliminado           BOOLEAN NOT NULL DEFAULT FALSE
);

CREATE INDEX idx_empresas_user_activo
    ON empresas (user_id)
    WHERE eliminado = false;

CREATE TRIGGER eventos_empresas
    AFTER INSERT OR UPDATE ON empresas
    FOR EACH ROW EXECUTE FUNCTION registrar_evento('empresas', 'nombre');

ALTER TABLE persona
    ADD COLUMN empresa_id INTEGER REFERENCES empresas(id) ON DELETE SET NULL;

CREATE INDEX idx_persona_empresa_id
    ON persona (user_id, empresa_id)
    WHERE eliminado = false AND empresa_id IS NOT NULL;
