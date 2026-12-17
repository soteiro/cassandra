# Cassandra

ERP personal autoalojado: proyectos y tareas, notas y documentos Markdown, CRM
personal y finanzas mensuales. Backend en Go, frontend en Angular y app Android
con Capacitor.

- **Autoalojar tu instancia:** [docs/SELF_HOSTING.md](docs/SELF_HOSTING.md)
- **Descargas** (binario del servidor y APK): [Releases](https://github.com/soteiro/cassandra/releases)
- **Cambios por versión:** [CHANGELOG.md](CHANGELOG.md)
- **Memoria de proyectos y MCP:** [docs/PROJECT_MEMORY.md](docs/PROJECT_MEMORY.md)
- **Crear y consultar tareas por MCP:** [docs/MCP_TASKS.md](docs/MCP_TASKS.md)
- **Planificar tareas en el calendario por MCP:** [docs/MCP_PLANIFICACION.md](docs/MCP_PLANIFICACION.md)
- **Leer notas de proyecto por MCP:** [docs/MCP_NOTAS.md](docs/MCP_NOTAS.md)
- **Configurar MCP en Codex, Claude Code y OpenCode:** [guía](docs/MCP_CLIENT_SETUP.md)

## Desarrollo

| Comando | Qué hace |
|---|---|
| `make dev-backend` | Backend con recarga en caliente (`air`). |
| `make dev-frontend` | Angular en http://localhost:4200 con proxy a la API. |
| `make test` | Tests de Go (requiere PostgreSQL; ver `backend/internal/testdb`). |
| `make test-frontend` | Tests unitarios del frontend (Vitest). |
| `make test-e2e` | Tests end-to-end (Playwright) contra backend y PostgreSQL reales. |
| `make build` | Binario `./cassandra-app` con el frontend embebido. |
| `make mobile` | APK de debug. |
| `cd frontend && pnpm start:demo` | Demo de portafolio en http://localhost:4200, sin backend. |

## Demo de portafolio

Build del frontend que no necesita backend: la API se simula en el navegador con datos
ficticios (`frontend/src/demo`) y cada visitante guarda sus cambios en su `localStorage`. No
incluye CRM ni finanzas. El build normal no la incluye (se activa con `fileReplacements` en la
configuración `demo` de `angular.json`).

- **Deploy:** `.github/workflows/deploy-demo.yml` la publica en Cloudflare Pages con cada push a
  `main` que toque el frontend. Necesita los secrets `CLOUDFLARE_API_TOKEN` (permiso
  *Account → Cloudflare Pages → Edit*) y `CLOUDFLARE_ACCOUNT_ID`.
- **Agente MCP en la demo:** el botón *Agente MCP* (aislado en `build:demo`) ejecuta las 13
  herramientas de `cassandra-memory` sobre `DemoDB` en el navegador con confirmación obligatoria
  antes de escribir, e incluye 4 escenarios guiados que funcionan sin API externa. Para consultas
  de texto libre, `frontend/functions/demo-agent.ts` expone `POST /demo-agent` en Cloudflare Pages:
  - **Proveedor principal:** Gemini Flash — configurar el secret `GEMINI_API_KEY` en Cloudflare
    Pages (*Settings → Variables and Secrets*; opcional `GEMINI_MODEL`, defecto `gemini-3.5-flash-lite`).
  - **Fallback secundario:** Cloudflare Workers AI — enlazado vía `[ai] binding = "AI"` en
    `frontend/wrangler.toml` (opcional `CF_AI_MODEL`, defecto `@cf/meta/llama-3.3-70b-instruct-fp8-fast`).
  - **Fallback final y límites:** si ambos proveedores fallan o se alcanza el rate-limit por IP
    (opcionalmente persistido en un binding KV `DEMO_RATE_LIMIT`, y orígenes extra en
    `DEMO_ALLOWED_ORIGINS`), la UI avisa de disponibilidad y degrada a escenarios guiados.
- **Mantenerla al día:** si cambia un endpoint, actualiza `src/demo/mock/api.ts`; los datos de
  ejemplo están en `src/demo/mock/seed.ts`. Si cambia la forma de los datos guardados, sube
  `DB_VERSION` en `src/demo/mock/db.ts` para que los visitantes reciban el seed nuevo. CI compila
  la demo y corre sus tests en cada PR.

El backend lee su configuración de `backend/.env` (ver la tabla de variables en la guía de autoalojamiento).
