package handlers

import (
	"net/http"
	"time"

	"cassandra/internal/calendario"
	"cassandra/middleware"
	"cassandra/repository"
)

const maxDiasAnaliticas = 366

// AnaliticasHandler expone GET /api/analiticas para la vista de analíticas.
type AnaliticasHandler struct {
	repo *repository.AnaliticasRepository
}

func NewAnaliticasHandler(repo *repository.AnaliticasRepository) *AnaliticasHandler {
	return &AnaliticasHandler{repo: repo}
}

// Resumen atiende GET /api/analiticas?rango=7d | ?desde=YYYY-MM-DD&hasta=YYYY-MM-DD [&ahora=YYYY-MM-DDTHH:MM].
func (h *AnaliticasHandler) Resumen(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Usuario no autenticado", http.StatusUnauthorized)
		return
	}

	q := r.URL.Query()
	ahora := time.Now()
	if a := q.Get("ahora"); a != "" {
		parsed, err := time.ParseInLocation("2006-01-02T15:04", a, ahora.Location())
		if err != nil {
			http.Error(w, "ahora inválido (YYYY-MM-DDTHH:MM)", http.StatusBadRequest)
			return
		}
		ahora = parsed
	}
	hoy := time.Date(ahora.Year(), ahora.Month(), ahora.Day(), 0, 0, 0, 0, ahora.Location())

	var desde, hasta time.Time
	desdeStr := q.Get("desde")
	hastaStr := q.Get("hasta")
	rango := q.Get("rango")

	if desdeStr != "" || hastaStr != "" {
		if desdeStr == "" || hastaStr == "" {
			http.Error(w, "desde y hasta son obligatorios juntos (YYYY-MM-DD)", http.StatusBadRequest)
			return
		}
		d0, err1 := time.ParseInLocation(calendario.Layout, desdeStr, ahora.Location())
		d1, err2 := time.ParseInLocation(calendario.Layout, hastaStr, ahora.Location())
		if err1 != nil || err2 != nil {
			http.Error(w, "formato de fecha inválido (YYYY-MM-DD)", http.StatusBadRequest)
			return
		}
		if d1.Before(d0) {
			http.Error(w, "hasta debe ser igual o posterior a desde", http.StatusBadRequest)
			return
		}
		dias := int(d1.Sub(d0).Hours()/24) + 1
		if dias > maxDiasAnaliticas {
			http.Error(w, "el rango máximo es de 366 días", http.StatusBadRequest)
			return
		}
		desde, hasta = d0, d1
	} else {
		switch rango {
		case "1d":
			desde, hasta = hoy, hoy
		case "", "7d":
			desde, hasta = hoy.AddDate(0, 0, -6), hoy
		case "14d":
			desde, hasta = hoy.AddDate(0, 0, -13), hoy
		case "30d":
			desde, hasta = hoy.AddDate(0, 0, -29), hoy
		default:
			http.Error(w, "rango inválido (1d, 7d, 14d, 30d)", http.StatusBadRequest)
			return
		}
	}

	finAnio, finMes := hasta.Year(), int(hasta.Month())
	if aStr, mStr := q.Get("finanzas_anio"), q.Get("finanzas_mes"); aStr != "" || mStr != "" {
		if aStr == "" || mStr == "" {
			http.Error(w, "finanzas_anio y finanzas_mes son obligatorios juntos", http.StatusBadRequest)
			return
		}
		a, err1 := atoi32(aStr)
		m, err2 := atoi32(mStr)
		if err1 != nil || err2 != nil || a < 2000 || a > 2100 || m < 1 || m > 12 {
			http.Error(w, "finanzas_anio o finanzas_mes inválido", http.StatusBadRequest)
			return
		}
		finAnio, finMes = a, m
	}

	res, err := h.repo.Resumen(r.Context(), userID, desde, hasta, ahora, finAnio, finMes)
	if err != nil {
		dbError(w, "Error al calcular las analíticas", err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

type periodoAnaliticasParams struct {
	periodo      string
	anio         int
	mes          int
	soloCobrados bool
	ahora        time.Time
}

func parsePeriodoAnaliticas(w http.ResponseWriter, r *http.Request) (periodoAnaliticasParams, bool) {
	q := r.URL.Query()
	ahora := time.Now()
	if a := q.Get("ahora"); a != "" {
		parsed, err := time.ParseInLocation("2006-01-02T15:04", a, ahora.Location())
		if err != nil {
			http.Error(w, "ahora inválido (YYYY-MM-DDTHH:MM)", http.StatusBadRequest)
			return periodoAnaliticasParams{}, false
		}
		ahora = parsed
	}

	periodo := q.Get("periodo")
	if periodo == "" {
		periodo = "mes"
	}
	switch periodo {
	case "mes", "3m", "6m", "anio", "historico":
	default:
		http.Error(w, "periodo inválido (mes, 3m, 6m, anio, historico)", http.StatusBadRequest)
		return periodoAnaliticasParams{}, false
	}

	anio, mes := ahora.Year(), int(ahora.Month())
	aStr, mStr := q.Get("anio"), q.Get("mes")
	if aStr != "" || mStr != "" {
		if periodo == "anio" && aStr != "" && mStr == "" {
			a, err := atoi32(aStr)
			if err != nil || a < 2000 || a > 2100 {
				http.Error(w, "anio inválido", http.StatusBadRequest)
				return periodoAnaliticasParams{}, false
			}
			anio = a
			mes = 12
		} else {
			if aStr == "" || mStr == "" {
				http.Error(w, "anio y mes son obligatorios juntos", http.StatusBadRequest)
				return periodoAnaliticasParams{}, false
			}
			a, err1 := atoi32(aStr)
			m, err2 := atoi32(mStr)
			if err1 != nil || err2 != nil || a < 2000 || a > 2100 || m < 1 || m > 12 {
				http.Error(w, "anio o mes inválido", http.StatusBadRequest)
				return periodoAnaliticasParams{}, false
			}
			anio, mes = a, m
		}
	}

	soloCobrados := false
	switch q.Get("solo_cobrados") {
	case "", "false", "0":
		soloCobrados = false
	case "true", "1":
		soloCobrados = true
	default:
		http.Error(w, "solo_cobrados inválido (true o false)", http.StatusBadRequest)
		return periodoAnaliticasParams{}, false
	}

	return periodoAnaliticasParams{
		periodo:      periodo,
		anio:         anio,
		mes:          mes,
		soloCobrados: soloCobrados,
		ahora:        ahora,
	}, true
}

// Rentabilidad atiende GET /api/analiticas/rentabilidad?periodo=mes|3m|6m|anio|historico[&anio=YYYY&mes=M][&solo_cobrados=true|false][&ahora=YYYY-MM-DDTHH:MM].
func (h *AnaliticasHandler) Rentabilidad(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Usuario no autenticado", http.StatusUnauthorized)
		return
	}

	p, ok := parsePeriodoAnaliticas(w, r)
	if !ok {
		return
	}

	res, err := h.repo.Rentabilidad(r.Context(), userID, p.periodo, p.anio, p.mes, p.soloCobrados, p.ahora)
	if err != nil {
		dbError(w, "Error al calcular la rentabilidad por proyecto", err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

// Comercial atiende GET /api/analiticas/comercial?periodo=mes|3m|6m|anio|historico[&anio=YYYY&mes=M][&solo_cobrados=true|false][&ahora=YYYY-MM-DDTHH:MM].
func (h *AnaliticasHandler) Comercial(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Usuario no autenticado", http.StatusUnauthorized)
		return
	}

	p, ok := parsePeriodoAnaliticas(w, r)
	if !ok {
		return
	}

	res, err := h.repo.Comercial(r.Context(), userID, p.periodo, p.anio, p.mes, p.soloCobrados, p.ahora)
	if err != nil {
		dbError(w, "Error al calcular las analíticas comerciales", err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}
