import { TestBed } from '@angular/core/testing';
import { provideRouter, Router } from '@angular/router';
import { vi } from 'vitest';
import { getDB, restablecer } from '../mock/db';
import { DemoMcpDrawer } from './demo-mcp-drawer';

describe('DemoMcpDrawer', () => {
  beforeEach(async () => {
    localStorage.clear();
    restablecer();
    await TestBed.configureTestingModule({
      imports: [DemoMcpDrawer],
      providers: [provideRouter([])],
    }).compileComponents();
  });

  it('renderiza dialog nativo accesible, aviso de proveedores y los 4 escenarios guiados', () => {
    const fixture = TestBed.createComponent(DemoMcpDrawer);
    fixture.detectChanges();

    const el: HTMLElement = fixture.nativeElement;
    const dialog = el.querySelector('dialog')!;
    expect(dialog).not.toBeNull();
    expect(dialog.getAttribute('role')).toBeNull();
    expect(dialog.getAttribute('aria-modal')).toBeNull();
    expect(dialog.getAttribute('aria-labelledby')).toBe('demo-mcp-title');
    expect(el.querySelector('h1#demo-mcp-title')?.textContent).toContain('Agente MCP');
    expect(el.querySelector('.mcp-notice')?.textContent).toContain('Gemini Flash');
    expect(el.querySelectorAll('.mcp-scenario-card')).toHaveLength(4);
  });

  it('ejecuta un escenario con confirmación obligatoria y permite navegar a la ruta afectada', async () => {
    const fixture = TestBed.createComponent(DemoMcpDrawer);
    const router = TestBed.inject(Router);
    const navSpy = vi.spyOn(router, 'navigateByUrl').mockResolvedValue(true);
    fixture.detectChanges();

    const el: HTMLElement = fixture.nativeElement;
    const bloquesAntes = getDB().bloques.length;

    // Clic en el segundo escenario: "Planificar en huecos libres (PM)"
    const cards = el.querySelectorAll<HTMLButtonElement>('.mcp-scenario-card');
    cards[1].click();
    fixture.detectChanges();

    expect(getDB().bloques.length).toBe(bloquesAntes);
    const traces = el.querySelectorAll('details.mcp-trace');
    expect(traces.length).toBeGreaterThanOrEqual(3);

    const btnAplicar = Array.from(el.querySelectorAll<HTMLButtonElement>('button')).find((b) =>
      b.textContent?.includes('Aplicar cambio'),
    )!;
    expect(btnAplicar).toBeDefined();

    btnAplicar.click();
    await fixture.whenStable();
    fixture.detectChanges();

    expect(getDB().bloques.length).toBe(bloquesAntes + 1);

    const btnCalendario = Array.from(el.querySelectorAll<HTMLButtonElement>('.mcp-route-btn')).find(
      (b) => b.textContent?.includes('Ver calendario'),
    )!;
    expect(btnCalendario).toBeDefined();
    btnCalendario.click();
    expect(navSpy).toHaveBeenCalledWith('/calendario');
  });
});
