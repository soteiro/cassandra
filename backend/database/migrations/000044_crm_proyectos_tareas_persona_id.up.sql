-- Conectar Proyectos y Tareas con Contactos del CRM (persona_id) (#505).

ALTER TABLE proyectos
    ADD COLUMN persona_id INT REFERENCES persona(id) ON DELETE SET NULL;

CREATE INDEX idx_proyectos_user_persona
    ON proyectos (user_id, persona_id)
    WHERE eliminado = false AND persona_id IS NOT NULL;

ALTER TABLE tareas_proyectos
    ADD COLUMN persona_id INT REFERENCES persona(id) ON DELETE SET NULL;

CREATE INDEX idx_tareas_user_persona
    ON tareas_proyectos (user_id, persona_id)
    WHERE eliminado = false AND persona_id IS NOT NULL;
