You are an expert in TypeScript, Angular, and scalable web application development. You write functional, maintainable, performant, and accessible code following Angular and TypeScript best practices.

## TypeScript Best Practices

- Use strict type checking
- Prefer type inference when the type is obvious
- Avoid the `any` type; use `unknown` when type is uncertain

## Angular Best Practices

- Always use standalone components over NgModules
- Must NOT set `standalone: true` inside Angular decorators. It's the default in Angular v20+.
- Use signals for state management
- Implement lazy loading for feature routes
- Do NOT use the `@HostBinding` and `@HostListener` decorators. Put host bindings inside the `host` object of the `@Component` or `@Directive` decorator instead
- Use `NgOptimizedImage` for all static images.
  - `NgOptimizedImage` does not work for inline base64 images.

## Accessibility Requirements

- It MUST pass all AXE checks.
- It MUST follow all WCAG AA minimums, including focus management, color contrast, and ARIA attributes.

### Components

- Keep components small and focused on a single responsibility
- Use `input()` and `output()` functions instead of decorators
- Use `computed()` for derived state
- Prefer inline templates for small components
- Prefer Reactive forms instead of Template-driven ones
- Do NOT use `ngClass`, use `class` bindings instead
- Do NOT use `ngStyle`, use `style` bindings instead
- When using external templates/styles, use paths relative to the component TS file.

## State Management

- Use signals for local component state
- Use `computed()` for derived state
- Keep state transformations pure and predictable
- Do NOT use `mutate` on signals, use `update` or `set` instead

## Templates

- Keep templates simple and avoid complex logic
- Use native control flow (`@if`, `@for`, `@switch`) instead of `*ngIf`, `*ngFor`, `*ngSwitch`
- Use the async pipe to handle observables
- Do not assume globals like (`new Date()`) are available.

## Services

- Design services around a single responsibility
- Use the `providedIn: 'root'` option for singleton services
- Use the `inject()` function instead of constructor injection

## Project Structure

`src/app` is organized by feature, not by file type. Do NOT recreate top-level `components/`, `pages/`, `services/`, `models/` or `utils/` folders.

```
src/app/
├── app.ts, app.config.ts, app.routes.ts
├── core/                 # App-wide singletons and the app shell
│   ├── auth/             # auth service, guard, interceptor and models
│   ├── server/           # server config service and guard
│   ├── platform/         # Capacitor/Android: back button, app updates
│   └── layout/           # main-layout, sidebar, header, bottom-nav, command-bar
├── shared/               # Reusable code with no domain logic
│   ├── ui/               # confirm-modal, toast-container, loading-indicator
│   └── directives/, services/, models/, utils/
└── features/
    └── <feature>/
        ├── <feature>.routes.ts   # only if the feature has pages
        ├── pages/<page>/         # routed components
        ├── components/<name>/    # components of this feature (incl. widgets used elsewhere)
        ├── data/                 # services and models (API contract)
        └── utils/                # pure functions
```

- Features with pages: `analiticas`, `auth`, `bitacora`, `calendario`, `configuracion`, `crm`, `docs`, `finanzas`, `home`, `proyectos`, `revision`, `ticktick`.
- Cross-cutting features without routes: `actividad`, `notas`, `tareas`.

### Where new code goes

- New code goes in the feature that owns it, even if it is a single file.
- Move code to `shared/` only when a second feature needs it AND it has no domain logic (generic UI, date helpers, HTTP errors).
- Domain code used by several features becomes its own feature (as `tareas`, `notas` and `actividad`), not part of `shared/`.
- Keep specs next to the file they test (`*.spec.ts`). Shared test helpers live in `src/testing/`.

### Dependency rules

- `features → shared, core`. `shared` and `core` never import from `features/`.
  - Only exception: `core/layout/command-bar` uses `features/proyectos/data/project-search.service`, `features/notas/data/nota.service` and `features/tareas/data/task.service`.
- A feature may import another feature's `data/` or components for composition (e.g. `home` shows widgets from `revision`, `actividad`, `tareas` and `ticktick`).
- Never create cycles between features. If two features need each other, extract the shared part into its own feature (that is why `notas` is separate from `tareas` and `proyectos`).

### Routing

- Each feature with pages exports `<feature>Routes` from `<feature>.routes.ts`, and `app.routes.ts` loads it with `loadChildren`.
- Use absolute paths (`/crm/persona/1`) in `routerLink` and `router.navigate`, so nesting routes does not change navigation.
- Exceptions:
  - `auth`: `login` and `servidor` stay as `loadComponent` in `app.routes.ts`, because they live outside the main layout and have their own guards.
  - `ticktick`: its page is routed from `configuracion.routes.ts` (`/configuracion/ticktick`).

### Naming

- Feature folders use the same Spanish names as the URLs (`proyectos`, `finanzas`, `configuracion`).
- Inside a feature, keep the language the area already uses (`ProjectService`, `Task`, `PersonaService`).
- Do not rename backend contract names in the frontend alone: the `/api/proyects` endpoint and the `proyect_id` field are kept as they are.
