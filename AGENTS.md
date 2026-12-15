# AGENTS.md — Cassandra

Guía operativa del monorepo **Cassandra** (ERP personal autoalojado: Go + Angular + Capacitor Android + MCP).
Para reglas detalladas de Angular, signals y estructura de `frontend/src/app`, leer también [`frontend/AGENTS.md`](frontend/AGENTS.md).
Para el lenguaje de dominio (información personal, plantillas financieras vs. balance real), ver [`CONTEXT.md`](CONTEXT.md).

---

## 1. Arquitectura y límites del entorno

- **Backend (`backend/`):** Go 1.26 (`chi`, `pgx/v5`, `golang-migrate`, `go-sdk` MCP). Embebe el build de Angular en `backend/dist/` (`//go:embed`) en un único binario (`./cassandra-app`).
- **Frontend (`frontend/`):** Angular 22 standalone + signals + Tailwind 4 + Vitest + Playwright + Capacitor Android (`./cassandra-mobile.apk`).
- **Demo de portafolio (`frontend/src/demo/`):** Build `demo` que simula `/api/*` en el navegador (`localStorage`, sin CRM ni finanzas). **CI ejecuta `pnpm run build:demo` en cada PR.**
- **Conector MCP (`backend/cmd/cassandra-memory-mcp` y `backend/memorymcp/`):** Binario stdio independiente (`make build-memory-mcp`).
- **Bases de datos:**
  - **Local:** PostgreSQL local configurado en `backend/.env` (`DATABASE_URL_LOCAL`). Los tests de integración crean bases desechables `cassandra_test_<paquete>` (vía `backend/internal/testdb`) y E2E usa `cassandra_e2e`.
  - **Producción:** No hay acceso directo a la BD de producción. Toda lectura/escritura de tareas, memoria del proyecto, planificación y lectura de notas pasa **exclusivamente por el MCP `cassandra-memory`** (proyecto vinculado en `.cassandra-memory.json`, `proyecto_id: 2`).

---

## 2. Convenciones de Backend (Go)

- **Capas:** `handlers/` (HTTP, validación, ownership, códigos de estado) → `repository/` (SQL con `pgx/v5`) → `models/` (structs y DTOs). Rutas en `backend/server/router.go`.
- **Ownership y errores:** Reutilizar `handlers/ownership.go`, `repository/ownership.go` y `handlers/errors.go`. Nunca exponer datos de otro usuario ni filtrar información sensible (especialmente CRM/credenciales) en logs o mensajes de error.
- **Migraciones:** Crear siempre con `make migration name=<nombre_descriptivo>` en `backend/database/migrations/`. Deben incluir `.up.sql` y `.down.sql` idempotentes o reversibles.
- **Tests de integración (`backend/apitests/<modulo>/`):**
  - Usar `testdb.New(t, "<nombre_unico_paquete>")` para que `go test ./...` pueda correr paquetes en paralelo sin colisiones.
  - Para probar migraciones paso a paso, usar `testdb.NewEmpty(t, "<nombre_unico>")`.
- **Contratos públicos estables:** No renombrar `/api/proyects` ni `proyect_id` sin un plan explícito de transición (los consumen la APK, el MCP y Bruno).

---

## 3. Flujo Git, PRs y Releases

1. **Ramas:** Crear ramas descriptivas desde `qa` (o `main` si están sincronizadas): `feat/<tema>`, `fix/<tema>`, `refactor/<tema>`, `docs/<tema>`.
2. **Commits convencionales (requeridos por `release-please`):**
   - `feat(modulo): ...` → sube minor.
   - `fix(modulo): ...` / `perf(modulo): ...` → sube patch.
   - `refactor(modulo): ...`, `test(modulo): ...`, `docs(modulo): ...`, `chore(...): ...`.
3. **Promoción:** `rama` → PR hacia `qa` (corre CI y al mergear despliega a QA) → PR de `qa` hacia `main` → `release-please` genera el PR de versión, `CHANGELOG.md` y release.
4. **No modificar manualmente** `CHANGELOG.md` ni `.release-please-manifest.json`.

---

## 4. Definition of Done (Checklist antes de abrir/cerrar PR)

Según lo que toque el cambio, verificar:

- **Backend:**
  - `cd backend && gofmt -l .` sin salida (si hay archivos, correr `gofmt -w .`).
  - `cd backend && go vet ./...`
  - `cd backend && go test -race -count=1 ./...`
  - Si se tocó `memorymcp/`: verificar `make build-memory-mcp`.
- **Frontend:**
  - `cd frontend && pnpm run format:check` (si falla, `pnpm run format`).
  - `cd frontend && pnpm run test:ci`
  - `cd frontend && pnpm run build`
  - `cd frontend && pnpm run build:demo`
- **Endpoints / Contratos API:**
  - Actualizar la colección en `bruno/cassandra api/` y regenerar OpenAPI con `make docs`.
  - Si afecta a una vista incluida en la demo, actualizar `frontend/src/demo/mock/api.ts` (y subir `DB_VERSION` en `frontend/src/demo/mock/db.ts` si cambia el esquema guardado).
- **E2E (cuando cambia flujo crítico de UI/API):**
  - `make test-e2e` (recrea `cassandra_e2e` y corre Playwright).
- **Documentación:** actualizar la guía viva correspondiente (ver sección 6).

> **Honestidad de verificación:** Si un check no se pudo ejecutar en el entorno actual (p. ej. sin acceso a Postgres o sin Chromium), indicarlo explícitamente al usuario; nunca reportar un test como pasado si no corrió.

---

## 5. Protocolo de Trabajo y Registros Fiables (MCP `cassandra-memory`)

Este protocolo busca maximizar productividad y evitar que la memoria o las tareas queden desfasadas.

### Al iniciar una tarea o sesión
1. Leer contexto actual con `obtener_contexto(proyecto_id: 2)`.
2. Si hay una tarea en Cassandra, leer su detalle (`obtener_tarea`) antes de proponer o codear.
   - Si la tarea es amplia o ambigua, proponer un desglose en subtareas concretas con criterio de aceptación antes de implementar.
   - Al empezar la implementación, pasar la tarea a estado `En Curso` (`actualizar_tarea`); si todavía no tiene `estimacion_min`, proponer y registrar una estimación en minutos antes de empezar.
3. Si hay dudas sobre decisiones pasadas o notas del usuario, consultar `buscar_memoria` y `buscar_notas` (las notas son solo lectura; pertenecen al usuario).

### Durante el trabajo
- Mantener 1 subtarea = 1 alcance acotado y verificable.
- Si aparece un descubrimiento técnico importante, un trade-off o una opción descartada, registrarlo como ficha (`registrar_decision`) con estado `explorada`, `elegida` o `descartada` y fuentes reales.

### Al cerrar un hito, PR o sesión
1. **Actualizar la tarea en Cassandra (`actualizar_tarea`):**
   - Marcar `Terminado` solo cuando el código y las pruebas estén listos, registrando `tiempo_real_min` cuando haya dato real (sin inventarlo) para alimentar *Estimado vs. real* en `/analiticas`.
   - Si queda pendiente o bloqueada, actualizar el comentario con qué se logró y qué falta.
2. **Actualizar la memoria (`guardar_avance` / `registrar_decision`):**
   - **Regla de fiabilidad:** nunca declarar una ficha como `implementada` sin evidencia real (SHA de commit, PR, archivo modificado y resultado de tests).
   - No guardar transcripciones ni relleno; guardar decisiones, por qué se eligieron, qué se descartó y cuál es la próxima acción concreta (`que_sigue`).
   - Usar un `operacion_id` estable y descriptivo por avance (p. ej. `pr-185-pulso-backend`).

---

## 6. Mapa de Documentación (`docs/`)

### Guías vivas (fuente de verdad — actualizar cuando cambie su área)
| Documento | Qué cubre | Cuándo actualizar |
|---|---|---|
| [`README.md`](README.md) | Comandos de desarrollo, demo y enlaces principales | Al cambiar scripts, `Makefile` o flujo de demo |
| [`CONTEXT.md`](CONTEXT.md) | Glosario de dominio | Al introducir conceptos clave del negocio |
| [`frontend/AGENTS.md`](frontend/AGENTS.md) | Estándares Angular, features y reglas de dependencias | Al agregar features o cambiar patrones de frontend |
| [`docs/SELF_HOSTING.md`](docs/SELF_HOSTING.md) | Variables `.env`, despliegue y operación | Al agregar/cambiar env vars o requisitos de deploy |
| [`docs/CRM_ENCRYPTION.md`](docs/CRM_ENCRYPTION.md) | Cifrado del CRM, llaves, migración, rotación y recuperación | Al cambiar cifrado, formato, llaves o runbook del CRM |
| [`docs/ARQUITECTURA_Y_APK.md`](docs/ARQUITECTURA_Y_APK.md) | Entornos, CORS, binario embebido y build Android | Al cambiar CORS, build móvil o empaquetado |
| [`docs/PROJECT_MEMORY.md`](docs/PROJECT_MEMORY.md) | Memoria de proyectos y herramientas MCP | Al cambiar tools o reglas del MCP de memoria |
| [`docs/MCP_TASKS.md`](docs/MCP_TASKS.md) | Gestión de tareas vía MCP | Al cambiar herramientas o permisos de tareas MCP |
| [`docs/MCP_PLANIFICACION.md`](docs/MCP_PLANIFICACION.md) | Planificación y disponibilidad en calendario vía MCP | Al cambiar reglas de bloques, turnos o choques |
| [`docs/MCP_NOTAS.md`](docs/MCP_NOTAS.md) | Lectura de notas de proyecto vía MCP | Al cambiar `buscar_notas` |
| [`docs/MCP_CLIENT_SETUP.md`](docs/MCP_CLIENT_SETUP.md) | Configuración de Codex, Claude Code y OpenCode | Al cambiar flags, config o instalación del conector |
| [`docs/TICKTICK.md`](docs/TICKTICK.md) | Integración de TickTick en Home | Al cambiar sync, OAuth o campos de TickTick |

### Documentos históricos, planes y exploraciones (solo referencia; no asumir como implementados)
- `docs/PROJECT_MEMORY_PLAN.md` — plan original de implementación de memoria MCP.
- `docs/MCP_DESIGN.md` — diseño inicial previo a la implementación.
- `docs/CHATBOT_SCOPE.md` — propuesta exploratoria de chat integrado (no implementado).
- `docs/TICKTICK_SCOPE.md` — alcance de la primera versión de TickTick.
- `docs/AUDITORIA_TABS_MOBILE.md` — informe puntual de desbordes en móvil (oct 2026).
- `docs/AGENT_HARNESS_GO.md` — documento de referencia/investigación sobre agent harness en Go.
- `PRODUCT.md`, `DESIGN.md`, `memoria.md`, `tareas.md` en la raíz — notas fundacionales/referencia histórica; la fuente viva de tareas y memoria es Cassandra vía MCP.
