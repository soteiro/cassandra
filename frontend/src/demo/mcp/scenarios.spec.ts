import { getDB, restablecer } from '../mock/db';
import { ejecutarToolMcp } from './engine';
import { ESCENARIOS_GUIADOS, obtenerEscenarioGuiado, prepararEscenarioGuiado } from './scenarios';

describe('Escenarios guiados MCP de la demo', () => {
  beforeEach(() => {
    localStorage.clear();
    restablecer();
  });

  it('define 4 escenarios guiados accesibles por ID', () => {
    expect(ESCENARIOS_GUIADOS).toHaveLength(4);
    for (const esc of ESCENARIOS_GUIADOS) {
      expect(obtenerEscenarioGuiado(esc.id)).toBe(esc);
    }
  });

  it('ejecuta las lecturas sin mutar DemoDB y todas las escrituras requieren confirmación y aplican limpio', () => {
    const base = new Date(2026, 11, 16, 7, 30);

    for (const esc of ESCENARIOS_GUIADOS) {
      localStorage.clear();
      restablecer();

      const tareasAntes = getDB().tareas.length;
      const bloquesAntes = getDB().bloques.length;
      const logsAntes = getDB().logs.length;

      const { lecturas, escriturasPendientes } = prepararEscenarioGuiado(esc, base);
      expect(lecturas.length).toBeGreaterThan(0);
      for (const l of lecturas) {
        expect(l.resultado.ok).toBe(true);
        expect(l.resultado.mutoDB).toBe(false);
      }

      // Ninguna mutación ocurrió antes de confirmar las escrituras.
      expect(getDB().tareas.length).toBe(tareasAntes);
      expect(getDB().bloques.length).toBe(bloquesAntes);
      expect(getDB().logs.length).toBe(logsAntes);

      for (const w of escriturasPendientes) {
        expect(w.mode).toBe('write');
        expect(w.resumenConfirmacion).toBeTruthy();
        const res = ejecutarToolMcp(w.tool, w.args, { ahora: base });
        expect(res.ok).toBe(true);
        expect(res.mutoDB).toBe(true);
      }
    }
  });
});
