-- Revertir evolución comercial de persona e interacciones (#503).

DROP INDEX IF EXISTS idx_interacciones_persona_fecha;

ALTER TABLE interacciones
    DROP CONSTRAINT IF EXISTS interacciones_tipo_check,
    DROP COLUMN IF EXISTS fecha_interaccion,
    DROP COLUMN IF EXISTS tipo;

DROP TRIGGER IF EXISTS eventos_persona ON persona;
CREATE TRIGGER eventos_persona AFTER INSERT OR UPDATE ON persona
    FOR EACH ROW EXECUTE FUNCTION registrar_evento('persona', 'nombre,alias,entorno,informacion');

DROP INDEX IF EXISTS idx_persona_tipo_relacion;
DROP INDEX IF EXISTS idx_persona_seguimiento;

ALTER TABLE persona
    DROP CONSTRAINT IF EXISTS persona_tipo_relacion_check,
    DROP COLUMN IF EXISTS proximo_seguimiento_nota,
    DROP COLUMN IF EXISTS proximo_seguimiento_fecha,
    DROP COLUMN IF EXISTS origen,
    DROP COLUMN IF EXISTS tipo_relacion,
    DROP COLUMN IF EXISTS enlace,
    DROP COLUMN IF EXISTS telefono,
    DROP COLUMN IF EXISTS email,
    DROP COLUMN IF EXISTS cargo,
    DROP COLUMN IF EXISTS organizacion;
