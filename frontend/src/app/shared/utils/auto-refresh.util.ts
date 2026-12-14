import { DestroyRef, inject } from '@angular/core';

export interface AutorefrescoOptions {
  /** Si devuelve false, se omite la recarga en ese momento (p. ej. ya está cargando). */
  puedeRefrescar?: () => boolean;
}

export interface AutorefrescoHandle {
  /** Reinicia la cuenta regresiva tras una recarga manual o cambio de filtros/ruta. */
  reiniciar: () => void;
}

/**
 * Ejecuta `refrescar` cada `intervaloMs` mientras la pestaña esté visible.
 * Si la pestaña estuvo oculta al menos `intervaloMs`, refresca al volver a primer plano.
 * Debe llamarse dentro de un contexto de inyección (constructor o inicializador de campo).
 */
export function registrarAutorefresco(
  refrescar: () => void,
  intervaloMs: number,
  options: AutorefrescoOptions = {},
): AutorefrescoHandle {
  const destroyRef = inject(DestroyRef);
  let ultimaActualizacion = Date.now();
  let timer: ReturnType<typeof setInterval> | null = null;

  const ejecutarSiCorresponde = (): boolean => {
    if (typeof document !== 'undefined' && document.visibilityState === 'hidden') return false;
    if (options.puedeRefrescar && !options.puedeRefrescar()) return false;
    ultimaActualizacion = Date.now();
    refrescar();
    return true;
  };

  const programar = () => {
    if (timer !== null) clearInterval(timer);
    timer = setInterval(ejecutarSiCorresponde, intervaloMs);
  };

  const reiniciar = () => {
    ultimaActualizacion = Date.now();
    programar();
  };

  const onVisibilityChange = () => {
    if (document.visibilityState !== 'visible') return;
    if (Date.now() - ultimaActualizacion < intervaloMs) return;
    if (ejecutarSiCorresponde()) {
      programar();
    }
  };

  programar();

  if (typeof document !== 'undefined') {
    document.addEventListener('visibilitychange', onVisibilityChange);
  }

  destroyRef.onDestroy(() => {
    if (timer !== null) {
      clearInterval(timer);
      timer = null;
    }
    if (typeof document !== 'undefined') {
      document.removeEventListener('visibilitychange', onVisibilityChange);
    }
  });

  return { reiniciar };
}
