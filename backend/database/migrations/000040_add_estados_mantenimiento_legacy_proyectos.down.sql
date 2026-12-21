-- Falla si ya hay proyectos en estado 'Mantenimiento' o 'Legacy'; hay que cambiarlos antes de bajar.
ALTER TABLE proyectos DROP CONSTRAINT IF EXISTS proyectos_estado_check;
ALTER TABLE proyectos ADD CONSTRAINT proyectos_estado_check
    CHECK (estado IN ('Idea', 'No Listado', 'Pendiente', 'En Proceso', 'Pausado', 'Completado', 'Cancelado'));
