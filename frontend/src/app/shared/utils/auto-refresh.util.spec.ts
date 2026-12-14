import { Component, signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { registrarAutorefresco } from './auto-refresh.util';

const INTERVALO = 5 * 60 * 1000;

function setVisibilityState(state: DocumentVisibilityState) {
  Object.defineProperty(document, 'visibilityState', {
    value: state,
    configurable: true,
  });
}

describe('registrarAutorefresco', () => {
  beforeEach(() => {
    vi.useFakeTimers();
    setVisibilityState('visible');
  });

  afterEach(() => {
    setVisibilityState('visible');
    vi.useRealTimers();
  });

  it('ejecuta la recarga cada intervalo mientras la pestaña está visible', () => {
    const refrescar = vi.fn();

    @Component({ template: '' })
    class Host {
      handle = registrarAutorefresco(refrescar, INTERVALO);
    }

    const fixture = TestBed.createComponent(Host);

    vi.advanceTimersByTime(INTERVALO - 1);
    expect(refrescar).not.toHaveBeenCalled();

    vi.advanceTimersByTime(1);
    expect(refrescar).toHaveBeenCalledTimes(1);

    vi.advanceTimersByTime(INTERVALO * 2);
    expect(refrescar).toHaveBeenCalledTimes(3);

    fixture.destroy();
  });

  it('omite los ticks mientras la pestaña está oculta y refresca al volver si ya pasó el intervalo', () => {
    const refrescar = vi.fn();

    @Component({ template: '' })
    class Host {
      handle = registrarAutorefresco(refrescar, INTERVALO);
    }

    const fixture = TestBed.createComponent(Host);

    setVisibilityState('hidden');
    vi.advanceTimersByTime(INTERVALO * 2);
    expect(refrescar).not.toHaveBeenCalled();

    setVisibilityState('visible');
    document.dispatchEvent(new Event('visibilitychange'));
    expect(refrescar).toHaveBeenCalledTimes(1);

    // El siguiente ciclo vuelve a contar completo desde el refresco al volver.
    vi.advanceTimersByTime(INTERVALO - 1);
    expect(refrescar).toHaveBeenCalledTimes(1);
    vi.advanceTimersByTime(1);
    expect(refrescar).toHaveBeenCalledTimes(2);

    fixture.destroy();
  });

  it('no refresca antes de tiempo si la pestaña vuelve a ser visible antes del intervalo', () => {
    const refrescar = vi.fn();

    @Component({ template: '' })
    class Host {
      handle = registrarAutorefresco(refrescar, INTERVALO);
    }

    const fixture = TestBed.createComponent(Host);

    setVisibilityState('hidden');
    vi.advanceTimersByTime(INTERVALO - 10_000);
    setVisibilityState('visible');
    document.dispatchEvent(new Event('visibilitychange'));
    expect(refrescar).not.toHaveBeenCalled();

    vi.advanceTimersByTime(10_000);
    expect(refrescar).toHaveBeenCalledTimes(1);

    fixture.destroy();
  });

  it('respeta puedeRefrescar y reinicia el contador al llamar reiniciar()', () => {
    const refrescar = vi.fn();
    const puede = signal(false);

    @Component({ template: '' })
    class Host {
      handle = registrarAutorefresco(refrescar, INTERVALO, { puedeRefrescar: () => puede() });
    }

    const fixture = TestBed.createComponent(Host);

    vi.advanceTimersByTime(INTERVALO);
    expect(refrescar).not.toHaveBeenCalled();

    puede.set(true);
    vi.advanceTimersByTime(INTERVALO / 2);
    fixture.componentInstance.handle.reiniciar();

    vi.advanceTimersByTime(INTERVALO - 1);
    expect(refrescar).not.toHaveBeenCalled();

    vi.advanceTimersByTime(1);
    expect(refrescar).toHaveBeenCalledTimes(1);

    fixture.destroy();
  });

  it('detiene el intervalo y el listener de visibilidad al destruirse el componente', () => {
    const refrescar = vi.fn();

    @Component({ template: '' })
    class Host {
      handle = registrarAutorefresco(refrescar, INTERVALO);
    }

    const fixture = TestBed.createComponent(Host);
    fixture.destroy();

    vi.advanceTimersByTime(INTERVALO * 3);
    setVisibilityState('visible');
    document.dispatchEvent(new Event('visibilitychange'));
    expect(refrescar).not.toHaveBeenCalled();
  });
});
