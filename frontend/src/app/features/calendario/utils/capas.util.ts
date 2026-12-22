/**
 * Capas que no son calendarios del servidor (bloques de trabajo y tiempo para trabajar):
 * se recuerdan en el navegador y se comparten entre /calendario y el widget del Home.
 */
export const CAPAS_LOCALES = {
  planificado: 'cassandra.calendario.planificado',
  libre: 'cassandra.calendario.libre',
} as const;

export type CapaLocal = keyof typeof CAPAS_LOCALES;

export function leerCapaLocal(capa: CapaLocal): boolean {
  try {
    return localStorage.getItem(CAPAS_LOCALES[capa]) !== 'oculto';
  } catch {
    return true;
  }
}

export function guardarCapaLocal(capa: CapaLocal, visible: boolean): void {
  try {
    localStorage.setItem(CAPAS_LOCALES[capa], visible ? 'visible' : 'oculto');
  } catch {
    // Sin almacenamiento la capa solo dura la sesión.
  }
}

export function leerCapasLocales(): Record<CapaLocal, boolean> {
  return {
    planificado: leerCapaLocal('planificado'),
    libre: leerCapaLocal('libre'),
  };
}
