-- Revertir ampliación de persona.tipo_relacion (#510).
-- Falla si ya hay personas con tipo_relacion 'ex_colega' o 'personal'; hay que cambiarlos antes de bajar.
ALTER TABLE persona
    DROP CONSTRAINT IF EXISTS persona_tipo_relacion_check;

ALTER TABLE persona
    ADD CONSTRAINT persona_tipo_relacion_check
        CHECK (tipo_relacion IN ('prospecto', 'cliente', 'aliado', 'ex_cliente', 'inactivo'));
