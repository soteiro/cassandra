// Package server arma el router HTTP de Cassandra: middlewares, rutas de la API y el
// frontend embebido. Está separado de main para poder levantar la API completa en tests.
package server

import (
	"encoding/json"
	"io"
	"io/fs"
	"net/http"
	"net/netip"
	"strings"
	"time"

	"cassandra/config"
	"cassandra/handlers"
	"cassandra/internal/ticktick"
	"cassandra/middleware"
	"cassandra/repository"

	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/go-chi/httprate"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Options reúne lo que necesita el router.
type Options struct {
	Config *config.Config
	DB     *pgxpool.Pool
	// Frontend es el build de Angular (raíz con index.html). nil: no se sirve frontend.
	Frontend       fs.FS
	Version        string
	TickTickClient *ticktick.Client
}

// NewRouter construye el handler HTTP completo de la aplicación.
func NewRouter(opts Options) http.Handler {
	cfg, db := opts.Config, opts.DB

	// Inicializar Capas (Inyección de Dependencias)
	userRepo := repository.NewUserRepository(db, cfg.CRMCipher)
	userHandler := handlers.NewUserHandler(userRepo)
	authRepo := repository.NewAuthRepository(db)
	authHandler := handlers.NewAuthHandler(userRepo, authRepo, cfg.JwtSecret)
	// Verifica que los ids referenciados en una petición (proyecto padre, persona, banco...)
	// sean del usuario autenticado.
	owner := repository.NewOwnership(db)
	projectRepo := repository.NewProjectRepository(db).WithCRMCipher(cfg.CRMCipher)
	projectHandler := handlers.NewProjectHandler(projectRepo, owner)
	integrationProjectsHandler := handlers.NewIntegrationProjectsHandler(projectRepo)
	tareasHandler := handlers.NewTareasHandler(repository.NewTareasRepository(db).WithCRMCipher(cfg.CRMCipher), owner)
	logsHandler := handlers.NewLogsHandler(repository.NewLogsRepository(db), owner)
	notasProyectoHandler := handlers.NewNotasProyectoHandler(repository.NewNotasProyectoRepository(db), owner)
	personaHandler := handlers.NewPersonaHandler(repository.NewPersonaRepository(db, cfg.CRMCipher))
	empresaHandler := handlers.NewEmpresaHandler(repository.NewEmpresaRepository(db, cfg.CRMCipher))
	interaccionesHandler := handlers.NewInteraccionesHandler(repository.NewInteraccionesRepository(db, cfg.CRMCipher), owner)
	oportunidadesHandler := handlers.NewOportunidadesHandler(repository.NewOportunidadesRepository(db, cfg.CRMCipher), owner)
	reflexionesHandler := handlers.NewReflexionesHandler(repository.NewReflexionesRepository(db, cfg.CRMCipher))
	finanzasHandler := handlers.NewFinanzasHandler(repository.NewFinanzasRepository(db), owner)
	listaDeseosHandler := handlers.NewListaDeseosHandler(repository.NewListaDeseosRepository(db), owner)
	documentosProyectoHandler := handlers.NewDocumentosProyectoHandler(repository.NewDocumentosProyectoRepository(db), owner)
	apiKeysRepo := repository.NewAPIKeyRepository(db)
	apiKeysHandler := handlers.NewAPIKeysHandler(apiKeysRepo)
	memoryHandler := handlers.NewProjectMemoryHandler(repository.NewProjectMemoryRepository(db))
	integrationTasksHandler := handlers.NewIntegrationTasksHandler(repository.NewIntegrationTasksRepository(db))
	actividadHandler := handlers.NewActividadHandler(repository.NewActividadRepository(db), owner)
	pronosticosHandler := handlers.NewPronosticosHandler(repository.NewPronosticosRepository(db), owner)
	calendarioRepo := repository.NewCalendarioRepository(db)
	revisionHandler := handlers.NewRevisionHandler(repository.NewRevisionRepository(db, calendarioRepo))
	calendarioHandler := handlers.NewCalendarioHandler(calendarioRepo, owner)
	planificacionHandler := handlers.NewPlanificacionHandler(calendarioRepo)
	analiticasHandler := handlers.NewAnaliticasHandler(repository.NewAnaliticasRepository(db, calendarioRepo).WithCRMCipher(cfg.CRMCipher))
	ticktickHandler := handlers.NewTickTickHandler(repository.NewTickTickRepository(db), cfg.TickTick, opts.TickTickClient)

	r := chi.NewRouter()

	// Middlewares globales (DEBEN definirse antes de registrar cualquier ruta)
	r.Use(chiMiddleware.RequestID)
	// IP real solo si viene de un proxy de confianza (antes: RealIP, falsificable).
	r.Use(middleware.TrustedRealIP(trustedProxies(cfg)))
	r.Use(middleware.RedactOAuthRequestURI)
	r.Use(chiMiddleware.Logger)
	r.Use(chiMiddleware.Recoverer)

	r.Use(cors.Handler(cors.Options{
		// La web se sirve desde el mismo origen que la API; CORS solo hace falta para el
		// dev server de Angular, la app Capacitor y orígenes extra de ALLOWED_ORIGINS.
		AllowedOrigins:   cfg.AllowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token", "Origin"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}))
	r.Use(httprate.LimitByIP(cfg.RateLimitPerMin, time.Minute))

	// Rutas públicas
	r.Get("/api/health", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})
	r.Get("/api/version", VersionHandler(opts.Version))
	r.Get("/api/", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]string{"response": "One Golang To Rule Them All"})
	})
	r.Get("/api/connections/ticktick/callback", ticktickHandler.Callback)

	// Grupo de rutas protegidas
	// Las keys se aceptan solo en estos grupos, con permisos por operación/proyecto.
	r.Route("/api/memory", func(r chi.Router) {
		r.Use(middleware.IntegrationAuth(cfg.JwtSecret, userRepo, apiKeysRepo))
		r.Get("/projects/{project_id}", memoryHandler.Context)
		r.Get("/projects/{project_id}/entries", memoryHandler.Search)
		r.Get("/projects/{project_id}/notes", memoryHandler.Notes)
		r.Post("/projects/{project_id}/advances", memoryHandler.Write)
	})
	r.Route("/api/integrations/projects/{project_id}/tasks", func(r chi.Router) {
		r.Use(middleware.IntegrationAuth(cfg.JwtSecret, userRepo, apiKeysRepo))
		r.Get("/", integrationTasksHandler.List)
		r.Post("/", integrationTasksHandler.Create)
		r.Get("/{task_id}", integrationTasksHandler.Get)
		r.Patch("/{task_id}", integrationTasksHandler.Update)
		r.Post("/{task_id}/bloques", planificacionHandler.Planificar)
	})
	r.Group(func(r chi.Router) {
		r.Use(middleware.IntegrationAuth(cfg.JwtSecret, userRepo, apiKeysRepo))
		r.Get("/api/integrations/projects", integrationProjectsHandler.List)
		r.Get("/api/integrations/calendar", planificacionHandler.Disponibilidad)
		r.Delete("/api/integrations/projects/{project_id}/bloques/{bloque_id}", planificacionHandler.QuitarBloque)
	})

	r.Group(func(r chi.Router) {
		r.Use(middleware.AuthMiddleware(cfg.JwtSecret, userRepo))
		r.Get("/api/connections/ticktick", ticktickHandler.Status)
		r.Post("/api/connections/ticktick/authorize", ticktickHandler.Authorize)
		r.Delete("/api/connections/ticktick", ticktickHandler.Disconnect)
		r.Get("/api/ticktick/tasks/today", ticktickHandler.Today)
		r.Get("/api/api-keys", apiKeysHandler.List)
		r.Post("/api/api-keys", apiKeysHandler.Create)
		r.Put("/api/api-keys/{key_id}", apiKeysHandler.Update)
		r.Delete("/api/api-keys/{key_id}", apiKeysHandler.Revoke)

		// Las cuentas se crean desde la terminal del servidor (cassandra-app create-user).
		r.Get("/api/users/{id}", userHandler.GetUser)
		r.Put("/api/users/{id}", userHandler.UpdateUser)
		r.Delete("/api/users/{id}", userHandler.DeleteUser)
		r.Post("/api/proyects", projectHandler.CreateProject)
		r.Get("/api/proyects", projectHandler.ListProject)

		r.Delete("/api/proyects/{id}", projectHandler.DeleteByID)
		r.Get("/api/proyects/{id}", projectHandler.GetByID)
		r.Get("/api/proyects/{id}/subproyectos", projectHandler.GetSubproyectos)
		r.Put("/api/proyects/{id}", projectHandler.Update)

		// Rutas de Tareas Protegidas
		r.Post("/api/tareas", tareasHandler.CreateTarea)
		r.Get("/api/tareas", tareasHandler.GetAllTareas)
		r.Get("/api/tareas/{id}", tareasHandler.GetTareaByID)
		r.Put("/api/tareas/{id}", tareasHandler.UpdateTarea)
		r.Delete("/api/tareas/{id}", tareasHandler.DeleteTarea)
		r.Get("/api/proyects/{proyect_id}/tareas", tareasHandler.GetTareasByProyecto)

		// Actividad: "Lo que hiciste" y "En qué quedaste"
		r.Get("/api/actividad/resumen", actividadHandler.Resumen)
		r.Get("/api/proyects/{proyect_id}/actividad", actividadHandler.PorProyecto)

		// Pronósticos: cuánto te demoras de verdad y cuándo terminaría un proyecto
		r.Get("/api/pronosticos/planificacion", pronosticosHandler.Planificacion)
		r.Get("/api/proyects/{proyect_id}/pronostico", pronosticosHandler.Proyecto)

		// Revisión semanal y preferencias del usuario
		r.Get("/api/revision/estancadas", revisionHandler.Estancadas)
		r.Get("/api/revision/pulso", revisionHandler.Pulso)
		r.Get("/api/revisiones", revisionHandler.List)
		r.Post("/api/revisiones", revisionHandler.Create)
		r.Get("/api/preferencias", revisionHandler.Preferencias)
		r.Put("/api/preferencias", revisionHandler.UpdatePreferencias)

		// Analíticas (tareas, proyectos, memoria del agente, capacidad y finanzas)
		r.Get("/api/analiticas", analiticasHandler.Resumen)
		r.Get("/api/analiticas/rentabilidad", analiticasHandler.Rentabilidad)
		r.Get("/api/analiticas/comercial", analiticasHandler.Comercial)

		// Calendario: deadlines, turnos y actividades
		r.Get("/api/calendario", calendarioHandler.Rango)
		r.Get("/api/calendarios", calendarioHandler.List)
		r.Post("/api/calendarios", calendarioHandler.Create)
		r.Put("/api/calendarios/{id}", calendarioHandler.Update)
		r.Delete("/api/calendarios/{id}", calendarioHandler.Delete)
		r.Put("/api/calendarios/{id}/ciclo", calendarioHandler.SetCiclo)
		r.Put("/api/calendarios/{id}/excepciones/{fecha}", calendarioHandler.SetExcepcion)
		r.Delete("/api/calendarios/{id}/excepciones/{fecha}", calendarioHandler.DeleteExcepcion)
		r.Post("/api/calendarios/{id}/actividades", calendarioHandler.CreateActividad)
		r.Get("/api/calendario/actividades/{id}", calendarioHandler.GetActividad)
		r.Put("/api/calendario/actividades/{id}", calendarioHandler.UpdateActividad)
		r.Delete("/api/calendario/actividades/{id}", calendarioHandler.DeleteActividad)
		r.Put("/api/calendario/actividades/{id}/cancelaciones/{fecha}", calendarioHandler.Cancelar)
		r.Delete("/api/calendario/actividades/{id}/cancelaciones/{fecha}", calendarioHandler.Restaurar)
		r.Get("/api/calendario/horario-base", planificacionHandler.HorarioBase)
		r.Put("/api/calendario/horario-base", planificacionHandler.SetHorarioBase)
		r.Delete("/api/calendario/bloques/{id}", planificacionHandler.DeleteBloque)

		// Rutas de Logs en Crudo de Proyectos
		r.Post("/api/proyects/{proyect_id}/logs", logsHandler.CreateLog)
		r.Get("/api/proyects/{proyect_id}/logs", logsHandler.GetLogsByProyecto)
		r.Get("/api/logs/{id}", logsHandler.GetLogByID)
		r.Put("/api/logs/{id}", logsHandler.UpdateLog)
		r.Delete("/api/logs/{id}", logsHandler.DeleteLog)

		// Rutas de Notas de Proyectos
		r.Post("/api/proyects/{proyect_id}/notas", notasProyectoHandler.Create)
		r.Get("/api/proyects/{proyect_id}/notas", notasProyectoHandler.GetByProyectoID)
		r.Get("/api/tareas/{tarea_id}/notas", notasProyectoHandler.GetByTareaID)
		r.Post("/api/tareas/{tarea_id}/notas", notasProyectoHandler.Create)
		r.Post("/api/notas", notasProyectoHandler.Create)
		r.Get("/api/notas", notasProyectoHandler.GetAll)
		r.Get("/api/notas/{id}", notasProyectoHandler.GetByID)
		r.Put("/api/notas/{id}", notasProyectoHandler.Update)
		r.Delete("/api/notas/{id}", notasProyectoHandler.Delete)

		// Rutas de Documentos de Proyectos
		r.Post("/api/proyects/{proyect_id}/documentos", documentosProyectoHandler.Create)
		r.Get("/api/proyects/{proyect_id}/documentos", documentosProyectoHandler.GetByProyectoID)
		r.Get("/api/documentos/{id}", documentosProyectoHandler.GetByID)
		r.Put("/api/documentos/{id}", documentosProyectoHandler.Update)
		r.Delete("/api/documentos/{id}", documentosProyectoHandler.Delete)

		// Rutas de Personas
		r.Post("/api/personas", personaHandler.Create)
		r.Get("/api/personas", personaHandler.GetAll)
		r.Get("/api/personas/{id}", personaHandler.GetByID)
		r.Put("/api/personas/{id}", personaHandler.Update)
		r.Delete("/api/personas/{id}", personaHandler.Delete)
		r.Get("/api/personas/{persona_id}/proyectos", projectHandler.GetByPersonaID)
		r.Get("/api/personas/{persona_id}/tareas", tareasHandler.GetTareasByPersona)

		// Rutas de Empresas del CRM (no expuestas en /api/integrations/*)
		r.Get("/api/empresas", empresaHandler.GetAll)
		r.Post("/api/empresas", empresaHandler.Create)
		r.Put("/api/empresas/{id}", empresaHandler.Update)
		r.Delete("/api/empresas/{id}", empresaHandler.Delete)

		// Rutas de Interacciones de Personas
		r.Post("/api/personas/{persona_id}/interacciones", interaccionesHandler.Create)
		r.Get("/api/personas/{persona_id}/interacciones", interaccionesHandler.GetByPersonaID)
		r.Post("/api/interacciones", interaccionesHandler.Create)
		r.Get("/api/interacciones", interaccionesHandler.GetAll)
		r.Get("/api/interacciones/{id}", interaccionesHandler.GetByID)
		r.Put("/api/interacciones/{id}", interaccionesHandler.Update)
		r.Delete("/api/interacciones/{id}", interaccionesHandler.Delete)

		// Rutas de Oportunidades Comerciales
		r.Post("/api/personas/{persona_id}/oportunidades", oportunidadesHandler.Create)
		r.Get("/api/personas/{persona_id}/oportunidades", oportunidadesHandler.GetAll)
		r.Post("/api/oportunidades", oportunidadesHandler.Create)
		r.Get("/api/oportunidades", oportunidadesHandler.GetAll)
		r.Get("/api/oportunidades/{id}", oportunidadesHandler.GetByID)
		r.Put("/api/oportunidades/{id}", oportunidadesHandler.Update)
		r.Delete("/api/oportunidades/{id}", oportunidadesHandler.Delete)

		// Rutas de Reflexiones
		r.Post("/api/reflexiones", reflexionesHandler.Create)
		r.Get("/api/reflexiones", reflexionesHandler.GetAll)
		r.Get("/api/reflexiones/{id}", reflexionesHandler.GetByID)
		r.Put("/api/reflexiones/{id}", reflexionesHandler.Update)
		r.Delete("/api/reflexiones/{id}", reflexionesHandler.Delete)

		// Rutas de Finanzas
		r.Post("/api/finanzas/bancos", finanzasHandler.CreateBanco)
		r.Get("/api/finanzas/bancos", finanzasHandler.GetBancos)
		r.Get("/api/finanzas/bancos/{id}", finanzasHandler.GetBancoByID)
		r.Put("/api/finanzas/bancos/{id}", finanzasHandler.UpdateBanco)
		r.Delete("/api/finanzas/bancos/{id}", finanzasHandler.DeleteBanco)

		r.Post("/api/finanzas/grupos", finanzasHandler.CreateGrupoItem)
		r.Get("/api/finanzas/grupos", finanzasHandler.GetGruposItems)
		r.Get("/api/finanzas/grupos/{id}", finanzasHandler.GetGrupoItemByID)
		r.Put("/api/finanzas/grupos/{id}", finanzasHandler.UpdateGrupoItem)
		r.Delete("/api/finanzas/grupos/{id}", finanzasHandler.DeleteGrupoItem)

		r.Post("/api/finanzas/movimientos-esperados", finanzasHandler.CreateMovimientoEsperado)
		r.Get("/api/finanzas/movimientos-esperados", finanzasHandler.GetMovimientosEsperados)
		r.Get("/api/finanzas/movimientos-esperados/{id}", finanzasHandler.GetMovimientoEsperadoByID)
		r.Put("/api/finanzas/movimientos-esperados/{id}", finanzasHandler.UpdateMovimientoEsperado)
		r.Delete("/api/finanzas/movimientos-esperados/{id}", finanzasHandler.DeleteMovimientoEsperado)

		r.Post("/api/finanzas/plantilla", finanzasHandler.CreatePlantilla)
		r.Get("/api/finanzas/plantilla", finanzasHandler.GetPlantillaByPeriodo)
		r.Get("/api/finanzas/plantilla/{id}", finanzasHandler.GetPlantillaByID)
		r.Put("/api/finanzas/plantilla/{id}", finanzasHandler.UpdatePlantilla)
		r.Delete("/api/finanzas/plantilla/{id}", finanzasHandler.DeletePlantilla)

		r.Get("/api/finanzas/resumen", finanzasHandler.GetResumenPeriodo)
		r.Post("/api/finanzas/clonar", finanzasHandler.ClonarPeriodo)

		// Rutas de Lista de Deseos
		r.Post("/api/lista-deseos", listaDeseosHandler.Create)
		r.Get("/api/lista-deseos", listaDeseosHandler.GetAll)
		r.Get("/api/lista-deseos/{id}", listaDeseosHandler.GetByID)
		r.Put("/api/lista-deseos/{id}", listaDeseosHandler.Update)
		r.Delete("/api/lista-deseos/{id}", listaDeseosHandler.Delete)
	})

	r.Post("/api/auth/login", authHandler.Login)
	r.Post("/api/auth/refresh", authHandler.Refresh)
	r.Post("/api/auth/logout", authHandler.Logout)
	r.Get("/api/auth/me", authHandler.Me)

	// Servidor de Archivos Estáticos y Fallback SPA (DEBE ir al final de las rutas)
	// Solo GET/HEAD: así un método no registrado en una ruta de la API (p. ej. PATCH
	// /api/documentos/1) responde 405 en vez de caer en el SPA y dar 404.
	spa := spaHandler(opts.Frontend)
	serveSPA := func(w http.ResponseWriter, req *http.Request) {
		// GET a una ruta de la API que solo existe con otro método (p. ej. GET /api/auth/login).
		if strings.HasPrefix(req.URL.Path, "/api") {
			if allowed := allowedMethods(r, req.URL.Path); len(allowed) > 0 {
				w.Header().Set("Allow", strings.Join(allowed, ", "))
				http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
				return
			}
		}
		spa.ServeHTTP(w, req)
	}
	r.Get("/*", serveSPA)
	r.Head("/*", serveSPA)

	return r
}

// VersionHandler expone la versión desplegada (deploy y botón de actualizaciones).
func VersionHandler(version string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"version": version})
	}
}

// spaHandler sirve los archivos del frontend y, para cualquier otra ruta que no sea de
// la API, index.html (las rutas las resuelve Angular).
func spaHandler(dist fs.FS) http.Handler {
	if dist == nil {
		return http.HandlerFunc(http.NotFound)
	}
	fileServer := http.FileServer(http.FS(dist))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Si la petición es hacia la API y no coincidió con ninguna ruta anterior
		if strings.HasPrefix(r.URL.Path, "/api") {
			http.NotFound(w, r)
			return
		}

		// Comprobar si el archivo solicitado existe (ej: favicon.ico, main.js, styles.css)
		path := strings.TrimPrefix(r.URL.Path, "/")
		if path != "" {
			if f, err := dist.Open(path); err == nil {
				stat, statErr := f.Stat()
				_ = f.Close()
				if statErr == nil && !stat.IsDir() {
					fileServer.ServeHTTP(w, r)
					return
				}
			}
		}

		// Si no es un archivo estático, entregar index.html (SPA Fallback)
		indexFile, err := dist.Open("index.html")
		if err != nil {
			http.Error(w, "index.html no encontrado", http.StatusInternalServerError)
			return
		}
		defer indexFile.Close()

		stat, _ := indexFile.Stat()
		http.ServeContent(w, r, "index.html", stat.ModTime(), indexFile.(io.ReadSeeker))
	})
}

// trustedProxies devuelve los proxies configurados o, si la configuración se armó a mano
// (tests), los de por defecto.
func trustedProxies(cfg *config.Config) []netip.Prefix {
	if len(cfg.TrustedProxies) > 0 {
		return cfg.TrustedProxies
	}
	var prefixes []netip.Prefix
	for _, p := range config.DefaultTrustedProxies {
		prefixes = append(prefixes, netip.MustParsePrefix(p))
	}
	return prefixes
}

// allowedMethods devuelve los métodos con los que path coincide con una ruta concreta
// (no el comodín del SPA).
func allowedMethods(routes chi.Routes, path string) []string {
	var allowed []string
	for _, m := range []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
		rctx := chi.NewRouteContext()
		if routes.Match(rctx, m, path) && rctx.RoutePattern() != "/*" {
			allowed = append(allowed, m)
		}
	}
	return allowed
}
