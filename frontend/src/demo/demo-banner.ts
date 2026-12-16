import { cargarApi } from './demo.interceptor';

export interface AvisoDemoOpciones {
  onAbrirAgente?: () => void;
}

export interface AvisoDemoHandle {
  actualizarAgenteAbierto: (abierto: boolean) => void;
}

/**
 * Aviso fijo de la demo con botones para abrir el Agente MCP y restablecer los datos.
 * Es DOM plano a propósito: vive fuera de la app para no tocar el layout real.
 */
export function montarAvisoDemo(opciones: AvisoDemoOpciones = {}): AvisoDemoHandle {
  const existente = document.getElementById('demo-mcp-trigger') as HTMLButtonElement | null;
  if (document.getElementById('demo-aviso')) {
    return {
      actualizarAgenteAbierto: (abierto) => {
        existente?.setAttribute('aria-expanded', String(abierto));
      },
    };
  }

  const estilo = document.createElement('style');
  estilo.textContent = `
    #demo-aviso {
      position: fixed; z-index: 60; right: 1rem;
      bottom: calc(5rem + env(safe-area-inset-bottom));
      display: flex; align-items: center; gap: .45rem;
      max-width: calc(100vw - 2rem);
      padding: .4rem .5rem .4rem .8rem; border-radius: 999px;
      font: 500 12px/1.3 system-ui, sans-serif;
      color: var(--color-text-main, #e6e6e6);
      background: var(--color-surface, #1c1c1f);
      border: 1px solid var(--color-surface-border, #3a3a40);
      box-shadow: 0 6px 24px rgb(0 0 0 / .25);
    }
    @media (min-width: 768px) { #demo-aviso { bottom: 1rem; } }
    @media (max-width: 640px) { #demo-aviso .demo-extra { display: none; } }
    #demo-aviso strong { color: var(--color-primary-text, inherit); }
    #demo-aviso button {
      font: inherit; cursor: pointer; padding: .3rem .7rem; border-radius: 999px;
      color: inherit; background: transparent;
      border: 1px solid var(--color-surface-border, #3a3a40);
      white-space: nowrap;
    }
    #demo-aviso button:hover { background: var(--color-surface-border, #3a3a40); }
    #demo-aviso button:focus-visible { outline: 2px solid currentColor; outline-offset: 2px; }
    #demo-aviso #demo-mcp-trigger {
      background: var(--color-primary, #3b82f6);
      border-color: var(--color-primary, #3b82f6);
      color: var(--color-on-primary, #ffffff);
      font-weight: 600;
    }
    #demo-aviso #demo-mcp-trigger:hover {
      background: var(--color-primary-hover, var(--color-primary, #2563eb));
    }
  `;
  document.head.append(estilo);

  const aviso = document.createElement('aside');
  aviso.id = 'demo-aviso';
  aviso.setAttribute('aria-label', 'Aviso de demo');

  const texto = document.createElement('span');
  texto.innerHTML =
    '<strong>Demo</strong> · datos ficticios<span class="demo-extra">, guardados solo en tu navegador</span>';

  let botonAgente: HTMLButtonElement | null = null;
  if (opciones.onAbrirAgente) {
    botonAgente = document.createElement('button');
    botonAgente.id = 'demo-mcp-trigger';
    botonAgente.type = 'button';
    botonAgente.textContent = 'Agente MCP';
    botonAgente.title = 'Abrir consola del Agente MCP de Cassandra';
    botonAgente.setAttribute('aria-haspopup', 'dialog');
    botonAgente.setAttribute('aria-controls', 'demo-mcp-drawer');
    botonAgente.setAttribute('aria-expanded', 'false');
    botonAgente.addEventListener('click', () => opciones.onAbrirAgente?.());
  }

  const boton = document.createElement('button');
  boton.type = 'button';
  boton.textContent = 'Restablecer';
  boton.title = 'Volver a los datos de ejemplo';
  boton.addEventListener('click', async () => {
    if (confirm('¿Volver a los datos de ejemplo? Se perderán los cambios que hiciste.')) {
      const { restablecer } = await cargarApi();
      restablecer();
      window.location.reload();
    }
  });

  if (botonAgente) {
    aviso.append(texto, botonAgente, boton);
  } else {
    aviso.append(texto, boton);
  }
  document.body.append(aviso);

  return {
    actualizarAgenteAbierto: (abierto) => {
      botonAgente?.setAttribute('aria-expanded', String(abierto));
    },
  };
}
