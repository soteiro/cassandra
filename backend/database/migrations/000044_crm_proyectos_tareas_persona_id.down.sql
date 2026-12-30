-- Revertir vínculo persona_id en proyectos y tareas_proyectos (#505).

DROP INDEX IF EXISTS idx_tareas_user_persona;
ALTER TABLE tareas_proyectos
    DROP COLUMN IF EXISTS persona_id;

DROP INDEX IF EXISTS idx_proyectos_user_persona;
ALTER TABLE proyectos
    DROP COLUMN IF EXISTS persona_id;
