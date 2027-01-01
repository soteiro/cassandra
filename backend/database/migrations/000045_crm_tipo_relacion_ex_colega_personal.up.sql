-- Ampliar valores permitidos para persona.tipo_relacion con 'ex_colega' y 'personal' (#510).
ALTER TABLE persona
    DROP CONSTRAINT IF EXISTS persona_tipo_relacion_check;

ALTER TABLE persona
    ADD CONSTRAINT persona_tipo_relacion_check
        CHECK (tipo_relacion IN ('prospecto', 'cliente', 'aliado', 'ex_cliente', 'ex_colega', 'personal', 'inactivo'));
