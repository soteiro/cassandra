package config

import (
	"bytes"
	"encoding/base64"
	"slices"
	"strings"
	"testing"
)

func TestGetEnvInt(t *testing.T) {
	cases := []struct {
		name  string
		value string
		set   bool
		want  int
	}{
		{"sin variable usa el valor por defecto", "", false, 100},
		{"valor válido", "5000", true, 5000},
		{"valor no numérico usa el valor por defecto", "abc", true, 100},
		{"cero usa el valor por defecto", "0", true, 100},
		{"negativo usa el valor por defecto", "-5", true, 100},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if c.set {
				t.Setenv("RATE_LIMIT_PER_MIN", c.value)
			}
			if got := getEnvInt("RATE_LIMIT_PER_MIN", 100); got != c.want {
				t.Errorf("getEnvInt() = %d, se esperaba %d", got, c.want)
			}
		})
	}
}

func TestAllowedOrigins(t *testing.T) {
	if got := allowedOrigins(""); !slices.Equal(got, DefaultAllowedOrigins) {
		t.Errorf("sin ALLOWED_ORIGINS = %v, se esperaban los valores por defecto", got)
	}

	got := allowedOrigins(" https://cassandra.ejemplo.com/ , ,https://otra.ejemplo.com")
	want := append(append([]string{}, DefaultAllowedOrigins...), "https://cassandra.ejemplo.com", "https://otra.ejemplo.com")
	if !slices.Equal(got, want) {
		t.Errorf("allowedOrigins = %v, se esperaba %v", got, want)
	}
	if len(DefaultAllowedOrigins) != 5 {
		t.Error("allowedOrigins no debe modificar DefaultAllowedOrigins")
	}
}

func TestValidateJWTSecret(t *testing.T) {
	ok := strings.Repeat("a", MinJWTSecretLength)
	if got, err := validateJWTSecret("  " + ok + "\n"); err != nil || got != ok {
		t.Errorf("secreto válido rechazado: %q, %v", got, err)
	}
	for name, secret := range map[string]string{
		"vacío":                  "",
		"solo espacios":          "   ",
		"corto":                  strings.Repeat("a", MinJWTSecretLength-1),
		"el antiguo por defecto": "jtwsecretlasjkndlaskndlakmd",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := validateJWTSecret(secret); err == nil {
				t.Error("se esperaba error")
			}
		})
	}
}

func testCRMKey(seed byte) string {
	return base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{seed}, 32))
}

func TestLoadRequiresJWTSecret(t *testing.T) {
	t.Setenv("CRM_ENCRYPTION_KEYS", "k1:"+testCRMKey(0x10))
	t.Setenv("CRM_ENCRYPTION_ACTIVE_KEY_ID", "k1")
	t.Setenv("JWT_SECRET", "")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "JWT_SECRET") {
		t.Errorf("Load sin JWT_SECRET: err = %v, se esperaba un error que lo mencione", err)
	}

	t.Setenv("JWT_SECRET", strings.Repeat("s", 48))
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.JwtSecret != strings.Repeat("s", 48) {
		t.Error("Load no usó el JWT_SECRET del entorno")
	}
	if cfg.CRMCipher == nil || cfg.CRMCipher.ActiveKeyID() != "k1" {
		t.Errorf("Load no cargó CRMCipher correctamente: %v", cfg.CRMCipher)
	}
}

func TestLoadCRMKeysConfiguration(t *testing.T) {
	t.Setenv("JWT_SECRET", strings.Repeat("s", 48))
	t.Setenv("TICKTICK_CLIENT_ID", "")
	t.Setenv("TICKTICK_CLIENT_SECRET", "")
	t.Setenv("TICKTICK_REDIRECT_URI", "")
	t.Setenv("INTEGRATIONS_ENCRYPTION_KEY", "")

	t.Run("sin CRM_ENCRYPTION_KEYS falla", func(t *testing.T) {
		t.Setenv("CRM_ENCRYPTION_KEYS", "")
		t.Setenv("CRM_ENCRYPTION_ACTIVE_KEY_ID", "")
		if _, err := Load(); err == nil || !strings.Contains(err.Error(), "CRM_ENCRYPTION_KEYS") {
			t.Errorf("err = %v, se esperaba mención a CRM_ENCRYPTION_KEYS", err)
		}
	})

	t.Run("llave inválida no filtra el secreto", func(t *testing.T) {
		secreto := "SECRETO_QUE_NO_DEBE_SALIR_EN_ERROR"
		t.Setenv("CRM_ENCRYPTION_KEYS", "k1:"+secreto)
		t.Setenv("CRM_ENCRYPTION_ACTIVE_KEY_ID", "")
		_, err := Load()
		if err == nil {
			t.Fatal("se esperaba error")
		}
		if strings.Contains(err.Error(), secreto) {
			t.Errorf("el error filtró la llave: %v", err)
		}
	})

	t.Run("múltiples llaves con activa explícita", func(t *testing.T) {
		t.Setenv("CRM_ENCRYPTION_KEYS", "k1:"+testCRMKey(0x01)+",k2:"+testCRMKey(0x02))
		t.Setenv("CRM_ENCRYPTION_ACTIVE_KEY_ID", "k2")
		cfg, err := Load()
		if err != nil {
			t.Fatalf("Load: %v", err)
		}
		if cfg.CRMCipher.ActiveKeyID() != "k2" || !cfg.CRMCipher.HasKey("k1") {
			t.Errorf("anillo inesperado: active=%q keys=%v", cfg.CRMCipher.ActiveKeyID(), cfg.CRMCipher.KeyIDs())
		}
	})

	t.Run("rechaza reutilizar JWT_SECRET", func(t *testing.T) {
		k := testCRMKey(0x33)
		t.Setenv("JWT_SECRET", k)
		t.Setenv("CRM_ENCRYPTION_KEYS", "k1:"+k)
		t.Setenv("CRM_ENCRYPTION_ACTIVE_KEY_ID", "k1")
		if _, err := Load(); err == nil || !strings.Contains(err.Error(), "JWT_SECRET") {
			t.Errorf("se esperaba rechazo por reutilizar JWT_SECRET: %v", err)
		}
	})

	t.Run("rechaza reutilizar INTEGRATIONS_ENCRYPTION_KEY", func(t *testing.T) {
		k := testCRMKey(0x44)
		t.Setenv("TICKTICK_CLIENT_ID", "cid")
		t.Setenv("TICKTICK_CLIENT_SECRET", "csec")
		t.Setenv("TICKTICK_REDIRECT_URI", "https://cassandra.test/api/connections/ticktick/callback")
		t.Setenv("INTEGRATIONS_ENCRYPTION_KEY", k)
		t.Setenv("CRM_ENCRYPTION_KEYS", "k1:"+k)
		t.Setenv("CRM_ENCRYPTION_ACTIVE_KEY_ID", "k1")
		if _, err := Load(); err == nil || !strings.Contains(err.Error(), "INTEGRATIONS_ENCRYPTION_KEY") {
			t.Errorf("se esperaba rechazo por reutilizar INTEGRATIONS_ENCRYPTION_KEY: %v", err)
		}
	})
}

func TestParseTrustedProxies(t *testing.T) {
	got, err := parseTrustedProxies("")
	if err != nil || len(got) != 2 || got[0].String() != "127.0.0.0/8" {
		t.Errorf("por defecto = %v, %v", got, err)
	}
	got, err = parseTrustedProxies(" 10.0.0.5 , 192.168.1.0/24, ::1 ")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"10.0.0.5/32", "192.168.1.0/24", "::1/128"}
	for i, p := range got {
		if p.String() != want[i] {
			t.Errorf("prefijo %d = %s, se esperaba %s", i, p, want[i])
		}
	}
	if _, err := parseTrustedProxies("no-es-ip"); err == nil {
		t.Error("se esperaba error con un valor inválido")
	}
}

func TestParseHostAndListenAddr(t *testing.T) {
	cases := []struct {
		name     string
		hostEnv  string
		port     string
		wantHost string
		wantAddr string
	}{
		{"vacío usa 127.0.0.1 por defecto", "", "8080", DefaultHost, "127.0.0.1:8080"},
		{"solo espacios usa 127.0.0.1 por defecto", "   ", "8081", DefaultHost, "127.0.0.1:8081"},
		{"loopback explícito", " 127.0.0.1 ", "8080", "127.0.0.1", "127.0.0.1:8080"},
		{"todas las interfaces IPv4", "0.0.0.0", "8080", "0.0.0.0", "0.0.0.0:8080"},
		{"IPv6 loopback sin corchetes", "::1", "8080", "::1", "[::1]:8080"},
		{"IPv6 loopback con corchetes", "[::1]", "8080", "::1", "[::1]:8080"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			gotHost := parseHost(c.hostEnv)
			if gotHost != c.wantHost {
				t.Errorf("parseHost(%q) = %q, se esperaba %q", c.hostEnv, gotHost, c.wantHost)
			}
			cfg := &Config{Host: gotHost, Port: c.port}
			if gotAddr := cfg.ListenAddr(); gotAddr != c.wantAddr {
				t.Errorf("ListenAddr() = %q, se esperaba %q", gotAddr, c.wantAddr)
			}
		})
	}
}

func TestLoadHostDefaultAndOverride(t *testing.T) {
	t.Setenv("JWT_SECRET", strings.Repeat("s", 48))
	t.Setenv("CRM_ENCRYPTION_KEYS", "k1:"+testCRMKey(0x10))
	t.Setenv("CRM_ENCRYPTION_ACTIVE_KEY_ID", "k1")
	t.Setenv("HOST", "")
	t.Setenv("PORT", "8081")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Host != DefaultHost || cfg.ListenAddr() != "127.0.0.1:8081" {
		t.Errorf("default inesperado: host=%q addr=%q", cfg.Host, cfg.ListenAddr())
	}

	t.Setenv("HOST", "0.0.0.0")
	cfg, err = Load()
	if err != nil {
		t.Fatalf("Load con HOST=0.0.0.0: %v", err)
	}
	if cfg.Host != "0.0.0.0" || cfg.ListenAddr() != "0.0.0.0:8081" {
		t.Errorf("override inesperado: host=%q addr=%q", cfg.Host, cfg.ListenAddr())
	}
}
