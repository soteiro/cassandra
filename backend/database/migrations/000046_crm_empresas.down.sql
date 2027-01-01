DROP INDEX IF EXISTS idx_persona_empresa_id;
ALTER TABLE persona DROP COLUMN IF EXISTS empresa_id;
DROP TRIGGER IF EXISTS eventos_empresas ON empresas;
DROP INDEX IF EXISTS idx_empresas_user_activo;
DROP TABLE IF EXISTS empresas;
