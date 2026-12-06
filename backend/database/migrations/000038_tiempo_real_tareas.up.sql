-- Duración real invertida en una tarea (en minutos), para cruzar contra estimacion_min.
ALTER TABLE tareas_proyectos ADD COLUMN tiempo_real_min INTEGER
    CHECK (tiempo_real_min > 0 AND tiempo_real_min <= 10080);
