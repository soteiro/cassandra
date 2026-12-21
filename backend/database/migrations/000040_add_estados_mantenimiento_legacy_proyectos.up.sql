-- Agregar los estados 'Mantenimiento' y 'Legacy' al CHECK de proyectos.estado.
ALTER TABLE proyectos DROP CONSTRAINT IF EXISTS proyectos_estado_check;
ALTER TABLE proyectos ADD CONSTRAINT proyectos_estado_check
    CHECK (estado IN ('Idea', 'No Listado', 'Pendiente', 'En Proceso', 'Pausado', 'Mantenimiento', 'Legacy', 'Completado', 'Cancelado'));
