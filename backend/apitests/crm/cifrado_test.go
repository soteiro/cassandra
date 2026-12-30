package crm

import (
	"bytes"
	"context"
	"encoding/base64"
	"log"
	"net/http"
	"os/exec"
	"strings"
	"testing"
	"time"

	"cassandra/config"
	"cassandra/internal/apitest"
	"cassandra/internal/crmcrypto"
	"cassandra/internal/crmmigrate"
	"cassandra/models"
	"cassandra/repository"
	"cassandra/server"
)

func TestCRMPersisteCifradoEnSQLYLimitesMaximos(t *testing.T) {
	api, ana, _ := setup(t)
	ctx := context.Background()

	// Longitudes máximas exactas con caracteres Unicode multibyte (100/100/200).
	maxNombre := strings.Repeat("á", 100)
	maxAlias := strings.Repeat("ñ", 100)
	maxEntorno := strings.Repeat("é", 200)
	infoLarga := "Información privada confidencial " + strings.Repeat("detalle ", 300)

	var pMax models.PersonaResponse
	api.Do(ana, http.MethodPost, "/api/personas", map[string]any{
		"nombre": maxNombre, "alias": maxAlias, "entorno": maxEntorno, "informacion": infoLarga,
	}).Expect(t, http.StatusCreated).JSON(t, &pMax)
	if pMax.Nombre != maxNombre || pMax.Alias != maxAlias || pMax.Entorno != maxEntorno || pMax.Informacion != strings.TrimSpace(infoLarga) {
		t.Fatalf("roundtrip longitudes máximas alteró contenido")
	}

	// Campos opcionales vacíos conservan su comportamiento.
	var pVacia models.PersonaResponse
	api.Do(ana, http.MethodPost, "/api/personas", map[string]any{
		"nombre": "SoloNombreSecreto", "alias": "", "entorno": "", "informacion": "",
	}).Expect(t, http.StatusCreated).JSON(t, &pVacia)
	if pVacia.Alias != "" || pVacia.Entorno != "" || pVacia.Informacion != "" {
		t.Errorf("campos opcionales vacíos alterados: %+v", pVacia)
	}

	// Interacción y reflexión + borrado lógico de registros (también deben permanecer cifrados).
	pBorrada := createPersona(t, api, ana, "PersonaBorradaSecreta")
	iActiva := createInteraccion(t, api, ana, pMax.ID, "Interacción confidencial activa")
	iBorrada := createInteraccion(t, api, ana, pBorrada.ID, "Interacción confidencial borrada")
	rActiva := createReflexion(t, api, ana, "Reflexión íntima activa", "reflexion")
	rBorrada := createReflexion(t, api, ana, "Memoria íntima borrada", "memoria")

	api.Do(ana, http.MethodDelete, apitest.Path("/api/interacciones/%d", iBorrada.ID), nil).Expect(t, http.StatusNoContent)
	api.Do(ana, http.MethodDelete, apitest.Path("/api/reflexiones/%d", rBorrada.ID), nil).Expect(t, http.StatusNoContent)
	api.Do(ana, http.MethodDelete, apitest.Path("/api/personas/%d", pBorrada.ID), nil).Expect(t, http.StatusNoContent)

	// Verificación SQL directa: todas las filas (activas, es_yo y eliminadas) cifradas con enc:v1:test-k1:.
	rows, err := api.DB.Query(ctx, `SELECT nombre, COALESCE(alias,''), COALESCE(entorno,''), COALESCE(informacion,'') FROM persona`)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var nombre, alias, entorno, info string
		if err := rows.Scan(&nombre, &alias, &entorno, &info); err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(nombre, "enc:v1:test-k1:") {
			t.Errorf("persona.nombre sin formato cifrado: %q", nombre)
		}
		for _, opt := range []string{alias, entorno, info} {
			if opt != "" && !strings.HasPrefix(opt, "enc:v1:test-k1:") {
				t.Errorf("campo opcional de persona sin formato cifrado: %q", opt)
			}
		}
		joined := nombre + alias + entorno + info
		for _, plain := range []string{"SoloNombreSecreto", "PersonaBorradaSecreta", "Personal", "reflexiones y notas", maxNombre, "Información privada"} {
			if strings.Contains(joined, plain) {
				t.Errorf("persona contiene texto en claro %q en SQL", plain)
			}
		}
	}
	rows.Close()

	rows, err = api.DB.Query(ctx, `SELECT interaccion FROM interacciones`)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var texto string
		if err := rows.Scan(&texto); err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(texto, "enc:v1:test-k1:") || strings.Contains(texto, "confidencial") {
			t.Errorf("interacciones.interaccion sin cifrar en SQL: %q", texto)
		}
	}
	rows.Close()

	rows, err = api.DB.Query(ctx, `SELECT reflexion FROM reflexiones`)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var texto string
		if err := rows.Scan(&texto); err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(texto, "enc:v1:test-k1:") || strings.Contains(texto, "íntima") {
			t.Errorf("reflexiones.reflexion sin cifrar en SQL: %q", texto)
		}
	}
	rows.Close()

	// Verificar que eventos tampoco contiene texto en claro de persona.
	var evTexto string
	if err := api.DB.QueryRow(ctx, `SELECT COALESCE(string_agg(cambios::text, ' '), '') FROM eventos WHERE entidad IN ('persona','interaccion','reflexion')`).Scan(&evTexto); err != nil {
		t.Fatal(err)
	}
	for _, plain := range []string{"SoloNombreSecreto", "PersonaBorradaSecreta", "Interacción confidencial", "Reflexión íntima", "Memoria íntima", "enc:v1:"} {
		if strings.Contains(evTexto, plain) {
			t.Errorf("eventos expone %q: %s", plain, evTexto)
		}
	}

	// Verificar que --check pasa 100% limpio.
	if _, err := crmmigrate.Run(ctx, api.DB, api.CRMCipher, crmmigrate.Options{Check: true}); err != nil {
		t.Fatalf("crmmigrate --check falló tras operaciones HTTP: %v", err)
	}

	// Confirmar que los activos siguen legibles por API.
	if got := getInteraccion(t, api, ana, iActiva.ID); got.Interaccion != "Interacción confidencial activa" {
		t.Errorf("interacción activa: %+v", got)
	}
	if got := getReflexion(t, api, ana, rActiva.ID); got.Reflexion != "Reflexión íntima activa" {
		t.Errorf("reflexión activa: %+v", got)
	}
}

func TestCRMRechazaDatosAlteradosIntercambiadosOSinCipher(t *testing.T) {
	api, ana, beto := setup(t)
	ctx := context.Background()

	pAna := createPersona(t, api, ana, "SecretoDeAna")
	pBeto := createPersona(t, api, beto, "SecretoDeBeto")
	iAna := createInteraccion(t, api, ana, pAna.ID, "Interacción secreta")
	rAna := createReflexion(t, api, ana, "Reflexión secreta", "reflexion")

	// 1. Intercambio de ciphertext entre usuarios (falla por AAD con user_id).
	var encAna string
	if err := api.DB.QueryRow(ctx, `SELECT nombre FROM persona WHERE id = $1`, pAna.ID).Scan(&encAna); err != nil {
		t.Fatal(err)
	}
	if _, err := api.DB.Exec(ctx, `UPDATE persona SET nombre = $1 WHERE id = $2`, encAna, pBeto.ID); err != nil {
		t.Fatal(err)
	}
	resSwap := api.Do(beto, http.MethodGet, apitest.Path("/api/personas/%d", pBeto.ID), nil)
	resSwap.Expect(t, http.StatusInternalServerError)
	if strings.Contains(string(resSwap.Body), "SecretoDeAna") || strings.Contains(string(resSwap.Body), "enc:v1:") {
		t.Errorf("respuesta de error filtró contenido: %s", resSwap.Body)
	}

	// 2. Alteración de un carácter en el ciphertext de interacción.
	var encInt string
	if err := api.DB.QueryRow(ctx, `SELECT interaccion FROM interacciones WHERE id = $1`, iAna.ID).Scan(&encInt); err != nil {
		t.Fatal(err)
	}
	last := encInt[len(encInt)-1]
	alt := byte('A')
	if last == 'A' {
		alt = 'B'
	}
	tampered := encInt[:len(encInt)-1] + string(alt)
	if _, err := api.DB.Exec(ctx, `UPDATE interacciones SET interaccion = $1 WHERE id = $2`, tampered, iAna.ID); err != nil {
		t.Fatal(err)
	}
	api.Do(ana, http.MethodGet, apitest.Path("/api/interacciones/%d", iAna.ID), nil).Expect(t, http.StatusInternalServerError)

	// 3. Texto en claro inyectado directamente en BD (nunca fallback a texto en claro).
	if _, err := api.DB.Exec(ctx, `UPDATE reflexiones SET reflexion = 'texto en claro intruso' WHERE id = $1`, rAna.ID); err != nil {
		t.Fatal(err)
	}
	resPlain := api.Do(ana, http.MethodGet, apitest.Path("/api/reflexiones/%d", rAna.ID), nil)
	resPlain.Expect(t, http.StatusInternalServerError)
	if strings.Contains(string(resPlain.Body), "texto en claro intruso") {
		t.Errorf("la API devolvió texto en claro sin cifrar: %s", resPlain.Body)
	}

	// 4. Repositorios sin cifrador (nil) rechazan escritura y NO guardan nada en claro.
	var countBefore int
	if err := api.DB.QueryRow(ctx, `SELECT count(*) FROM persona`).Scan(&countBefore); err != nil {
		t.Fatal(err)
	}
	if _, err := repository.NewPersonaRepository(api.DB, nil).Create(ctx, &models.PersonaRequest{
		UserID: ana.ID, Nombre: "NuncaEnClaro",
	}); err == nil {
		t.Fatal("PersonaRepository sin cipher permitió Create")
	}
	if _, err := repository.NewInteraccionesRepository(api.DB, nil).Create(ctx, &models.InteraccionRequest{
		UserID: ana.ID, PersonaID: pAna.ID, Interaccion: "NuncaEnClaro",
	}); err == nil {
		t.Fatal("InteraccionesRepository sin cipher permitió Create")
	}
	if _, err := repository.NewReflexionesRepository(api.DB, nil).Create(ctx, &models.CreateReflexionRequest{
		UserID: ana.ID, Reflexion: "NuncaEnClaro",
	}); err == nil {
		t.Fatal("ReflexionesRepository sin cipher permitió Create")
	}
	if _, err := repository.NewUserRepository(api.DB, nil).Create(ctx, &models.UserRequest{
		Nombre: "UsuarioSinCipher", Email: "sincipher@crm.test", Password: "hash",
	}); err == nil {
		t.Fatal("UserRepository sin cipher permitió Create")
	}
	var countAfter int
	if err := api.DB.QueryRow(ctx, `SELECT count(*) FROM persona`).Scan(&countAfter); err != nil {
		t.Fatal(err)
	}
	if countAfter != countBefore {
		t.Errorf("se insertaron filas en persona pese a fallar el cifrador: antes=%d despues=%d", countBefore, countAfter)
	}
}

func TestCRMLogsYErroresNoFiltranDatosNiLlaves(t *testing.T) {
	api, ana, _ := setup(t)

	var logBuf bytes.Buffer
	prevOut := log.Writer()
	log.SetOutput(&logBuf)
	t.Cleanup(func() { log.SetOutput(prevOut) })

	const (
		secretNombre = "NOMBRE_ULTRA_SECRETO_154"
		secretAlias  = "ALIAS_ULTRA_SECRETO_154"
		secretEnt    = "ENTORNO_ULTRA_SECRETO_154"
		secretInfo   = "INFO_ULTRA_SECRETA_154"
		secretInter  = "INTERACCION_ULTRA_SECRETA_154"
		secretRefl   = "REFLEXION_ULTRA_SECRETA_154"
		secretBad    = "PAYLOAD_MALFORMADO_SECRETO_154"
		keyFragment  = "MDEyMzQ1Njc4OWFiY2RlZg"
	)

	var p models.PersonaResponse
	api.Do(ana, http.MethodPost, "/api/personas", map[string]any{
		"nombre": secretNombre, "alias": secretAlias, "entorno": secretEnt, "informacion": secretInfo,
	}).Expect(t, http.StatusCreated).JSON(t, &p)
	api.Do(ana, http.MethodGet, "/api/personas", nil).Expect(t, http.StatusOK)
	api.Do(ana, http.MethodGet, apitest.Path("/api/personas/%d", p.ID), nil).Expect(t, http.StatusOK)
	api.Do(ana, http.MethodPut, apitest.Path("/api/personas/%d", p.ID), map[string]any{
		"nombre": secretNombre + "_UPD", "informacion": secretInfo + "_UPD",
	}).Expect(t, http.StatusOK)

	i := createInteraccion(t, api, ana, p.ID, secretInter)
	api.Do(ana, http.MethodPut, apitest.Path("/api/interacciones/%d", i.ID), map[string]any{
		"interaccion": secretInter + "_UPD",
	}).Expect(t, http.StatusOK)

	r := createReflexion(t, api, ana, secretRefl, "reflexion")
	api.Do(ana, http.MethodPut, apitest.Path("/api/reflexiones/%d", r.ID), map[string]any{
		"reflexion": secretRefl + "_UPD",
	}).Expect(t, http.StatusOK)

	// Provocar errores representativos: JSON roto, largo excesivo, tipo inválido y fallo de descifrado.
	errResponses := []*apitest.Response{
		api.Do(ana, http.MethodPost, "/api/personas", `{"nombre":"`+secretBad),
		api.Do(ana, http.MethodPost, "/api/personas", map[string]any{"nombre": secretBad + strings.Repeat("x", 100)}),
		api.Do(ana, http.MethodPost, "/api/interacciones", `{"interaccion":"`+secretBad),
		api.Do(ana, http.MethodPost, "/api/reflexiones", `{"reflexion":"`+secretBad),
		api.Do(ana, http.MethodPost, "/api/reflexiones", map[string]any{"reflexion": secretRefl, "tipo": secretBad}),
	}
	// Corromper un registro para provocar error de descifrado en logs.
	if _, err := api.DB.Exec(context.Background(), `UPDATE persona SET nombre = 'enc:v1:test-k1:AAAA' WHERE id = $1`, p.ID); err != nil {
		t.Fatal(err)
	}
	errResponses = append(errResponses, api.Do(ana, http.MethodGet, apitest.Path("/api/personas/%d", p.ID), nil))

	forbidden := []string{
		secretNombre, secretAlias, secretEnt, secretInfo,
		secretInter, secretRefl, secretBad, keyFragment,
	}
	logs := logBuf.String()
	for _, s := range forbidden {
		if strings.Contains(logs, s) {
			t.Errorf("los logs filtraron %q:\n%s", s, logs)
		}
		for _, res := range errResponses {
			if strings.Contains(string(res.Body), s) {
				t.Errorf("una respuesta de error filtró %q: %s", s, res.Body)
			}
		}
	}
}

func TestCRMRotacionManualYLecturaDeRespaldoConLlaveAnterior(t *testing.T) {
	k1 := base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x61}, crmcrypto.KeySize))
	k2 := base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x62}, crmcrypto.KeySize))

	c1, err := crmcrypto.ParseKeyRing("k1:"+k1, "k1")
	if err != nil {
		t.Fatal(err)
	}
	c12, err := crmcrypto.ParseKeyRing("k1:"+k1+",k2:"+k2, "k2")
	if err != nil {
		t.Fatal(err)
	}
	c2Only, err := crmcrypto.ParseKeyRing("k2:"+k2, "k2")
	if err != nil {
		t.Fatal(err)
	}

	// 1. Operar normalmente con k1.
	api1 := apitest.NewWithOptions(t, "crm", server.Options{Config: &config.Config{CRMCipher: c1}})
	ana := newUser(t, api1, "ana@rot.test")
	p := createPersona(t, api1, ana, "ContactoParaRespaldo")
	inter := createInteraccion(t, api1, ana, p.ID, "Interacción cifrada con k1")
	refl := createReflexion(t, api1, ana, "Reflexión cifrada con k1", "memoria")

	// Guardar el valor cifrado con k1 (simulando un registro restaurado desde un respaldo anterior).
	ctx := context.Background()
	var backupEncNombre string
	if err := api1.DB.QueryRow(ctx, `SELECT nombre FROM persona WHERE id = $1`, p.ID).Scan(&backupEncNombre); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(backupEncNombre, "enc:v1:k1:") {
		t.Fatalf("ciphertext inicial inesperado: %q", backupEncNombre)
	}

	// Si pg_dump está disponible, comprobar que un dump de la base de test no contiene texto en claro ni llaves.
	if pgDump, err := exec.LookPath("pg_dump"); err == nil {
		var dbName string
		if err := api1.DB.QueryRow(ctx, `SELECT current_database()`).Scan(&dbName); err == nil {
			dumpCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
			defer cancel()
			connStr := api1.DB.Config().ConnString()
			out, dumpErr := exec.CommandContext(dumpCtx, pgDump, "--no-password", "--no-owner", connStr).CombinedOutput()
			if dumpErr == nil {
				dumpText := string(out)
				for _, secret := range []string{"ContactoParaRespaldo", "Interacción cifrada con k1", "Reflexión cifrada con k1", k1, k2} {
					if strings.Contains(dumpText, secret) {
						t.Errorf("pg_dump expuso %q", secret)
					}
				}
				if !strings.Contains(dumpText, "enc:v1:k1:") {
					t.Errorf("pg_dump no incluyó los ciphertexts esperados de %s", dbName)
				}
			}
		}
	}

	// 2. Rotar todos los datos en vivo de k1 -> k2 con ambas llaves configuradas.
	if _, err := crmmigrate.Run(ctx, api1.DB, c12, crmmigrate.Options{Rotate: true}); err != nil {
		t.Fatalf("rotación k1->k2: %v", err)
	}

	// 3. Con solo k2, el backend lee todo lo rotado correctamente.
	if got, err := repository.NewPersonaRepository(api1.DB, c2Only).GetById(ctx, p.ID, ana.ID); err != nil || got.Nombre != "ContactoParaRespaldo" {
		t.Fatalf("lectura con solo k2 tras rotar: got=%+v err=%v", got, err)
	}
	if got, err := repository.NewInteraccionesRepository(api1.DB, c2Only).GetByID(ctx, inter.ID, ana.ID); err != nil || got.Interaccion != "Interacción cifrada con k1" {
		t.Fatalf("interacción con solo k2: got=%+v err=%v", got, err)
	}
	if got, err := repository.NewReflexionesRepository(api1.DB, c2Only).GetByID(ctx, refl.ID, ana.ID); err != nil || got.Reflexion != "Reflexión cifrada con k1" {
		t.Fatalf("reflexión con solo k2: got=%+v err=%v", got, err)
	}

	// 4. Simular restauración de respaldo antiguo (cifrado con k1):
	// con solo k2 falla controlado; al volver a cargar k1 en el keyring (c12) se recupera íntegro.
	if _, err := api1.DB.Exec(ctx, `UPDATE persona SET nombre = $1 WHERE id = $2`, backupEncNombre, p.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := repository.NewPersonaRepository(api1.DB, c2Only).GetById(ctx, p.ID, ana.ID); err == nil {
		t.Fatal("solo k2 no debería poder leer un respaldo cifrado con k1")
	}
	if got, err := repository.NewPersonaRepository(api1.DB, c12).GetById(ctx, p.ID, ana.ID); err != nil || got.Nombre != "ContactoParaRespaldo" {
		t.Fatalf("restauración con llave anterior k1 en el keyring falló: got=%+v err=%v", got, err)
	}
}

func TestCRMCamposComercialesCifradosYSanitizadosEnEventos(t *testing.T) {
	api, ana, _ := setup(t)
	ctx := context.Background()

	var p models.PersonaResponse
	api.Do(ana, http.MethodPost, "/api/personas", map[string]any{
		"nombre":                    "ContactoComercialSecreto",
		"organizacion":              "EmpresaConfidencialSA",
		"cargo":                     "GerenteDeCompras",
		"email":                     "secreto@empresa.cl",
		"telefono":                  "+56987654321",
		"enlace":                    "https://linkedin.com/in/secreto-comercial",
		"tipo_relacion":             "cliente",
		"origen":                    "referido",
		"proximo_seguimiento_fecha": "2026-12-31",
		"proximo_seguimiento_nota":  "Negociar tarifa secreta de 2M",
	}).Expect(t, http.StatusCreated).JSON(t, &p)

	// Actualizar para generar también evento de UPDATE.
	api.Do(ana, http.MethodPut, apitest.Path("/api/personas/%d", p.ID), map[string]any{
		"organizacion":             "EmpresaActualizadaSA",
		"proximo_seguimiento_nota": "Enviar contrato confidencial",
	}).Expect(t, http.StatusOK)

	// Verificar en SQL que las 6 columnas nuevas sensibles están cifradas.
	var org, cargo, email, tel, enlace, nota string
	err := api.DB.QueryRow(ctx, `
		SELECT COALESCE(organizacion,''), COALESCE(cargo,''), COALESCE(email,''),
		       COALESCE(telefono,''), COALESCE(enlace,''), COALESCE(proximo_seguimiento_nota,'')
		FROM persona WHERE id = $1`, p.ID).Scan(&org, &cargo, &email, &tel, &enlace, &nota)
	if err != nil {
		t.Fatal(err)
	}
	for name, val := range map[string]string{
		"organizacion": org, "cargo": cargo, "email": email,
		"telefono": tel, "enlace": enlace, "proximo_seguimiento_nota": nota,
	} {
		if !strings.HasPrefix(val, "enc:v1:test-k1:") {
			t.Errorf("persona.%s sin formato cifrado: %q", name, val)
		}
	}

	// Verificar que eventos no expone ningún dato sensible ni ciphertexts.
	var evTexto string
	if err := api.DB.QueryRow(ctx, `
		SELECT COALESCE(string_agg(cambios::text, ' '), '')
		FROM eventos WHERE entidad = 'persona' AND entidad_id = $1`, p.ID).Scan(&evTexto); err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{
		"ContactoComercialSecreto", "EmpresaConfidencialSA", "EmpresaActualizadaSA",
		"GerenteDeCompras", "secreto@empresa.cl", "+56987654321",
		"linkedin.com/in/secreto-comercial", "Negociar tarifa secreta", "Enviar contrato confidencial",
		"enc:v1:",
	} {
		if strings.Contains(evTexto, secret) {
			t.Errorf("eventos expuso %q: %s", secret, evTexto)
		}
	}

	if _, err := crmmigrate.Run(ctx, api.DB, api.CRMCipher, crmmigrate.Options{Check: true}); err != nil {
		t.Fatalf("crmmigrate --check falló con campos comerciales: %v", err)
	}
}
