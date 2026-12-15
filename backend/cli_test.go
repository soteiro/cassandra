package main

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"cassandra/internal/crmcrypto"
	"cassandra/internal/testdb"
	"cassandra/repository"

	"golang.org/x/crypto/bcrypt"
)

func fixedPassword(p string) passwordPrompt {
	return func(bool) (string, error) { return p, nil }
}

func testCLICipher(t *testing.T) *crmcrypto.Cipher {
	t.Helper()
	c, err := crmcrypto.ParseKeyRing("cli-k1:MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY=", "cli-k1")
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestRunCommandCreateAndResetUser(t *testing.T) {
	db := testdb.New(t, "main")
	cipher := testCLICipher(t)
	repo := repository.NewUserRepository(db, cipher)
	ctx := context.Background()
	var out bytes.Buffer

	err := runCommand(ctx, []string{"create-user", "--email", "ada@cassandra.test", "--nombre", "Ada"}, db, cipher, fixedPassword("clave-segura"), &out)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "Usuario creado: ada@cassandra.test") {
		t.Errorf("salida = %q", out.String())
	}

	out.Reset()
	err = runCommand(ctx, []string{"reset-password", "--email", "ada@cassandra.test"}, db, cipher, fixedPassword("clave-nueva-1"), &out)
	if err != nil {
		t.Fatal(err)
	}
	user, _ := repo.GetByEmail(ctx, "ada@cassandra.test")
	if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte("clave-nueva-1")) != nil {
		t.Error("reset-password no cambió la contraseña")
	}
}

func TestRunCommandErrors(t *testing.T) {
	db := testdb.New(t, "main")
	cipher := testCLICipher(t)
	ctx := context.Background()
	var out bytes.Buffer

	if err := runCommand(ctx, []string{"borrar-todo"}, db, cipher, fixedPassword("x"), &out); err == nil {
		t.Error("un subcomando desconocido debería fallar")
	}
	if !strings.Contains(out.String(), "Uso:") {
		t.Error("debería mostrar la ayuda")
	}
	if err := runCommand(ctx, []string{"create-user", "--nombre", "Sin email"}, db, cipher, fixedPassword("clave-segura"), &out); err == nil {
		t.Error("create-user sin email debería fallar")
	}
	if err := runCommand(ctx, []string{"create-user", "--flag-que-no-existe"}, db, cipher, fixedPassword("x"), &out); err == nil {
		t.Error("un flag desconocido debería fallar")
	}
}

func TestRunCommandSeedDemo(t *testing.T) {
	db := testdb.New(t, "main")
	cipher := testCLICipher(t)
	var out bytes.Buffer

	err := runCommand(context.Background(), []string{"seed-demo", "--email", "qa@cassandra.local"}, db, cipher, fixedPassword("demo-segura-123"), &out)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "Datos demo creados para qa@cassandra.local") {
		t.Errorf("salida = %q", out.String())
	}
}

func TestRunCommandMigrateCRMEncryption(t *testing.T) {
	db := testdb.New(t, "main")
	cipher := testCLICipher(t)
	ctx := context.Background()

	var userID int
	if err := db.QueryRow(ctx, `INSERT INTO users (nombre, email, password) VALUES ('Ana', 'ana@cli.test', 'hash') RETURNING id`).Scan(&userID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, `INSERT INTO persona (user_id, nombre, alias, entorno, informacion, es_yo) VALUES ($1, 'SecretoPersonaCLI', 'AliasCLI', 'Trabajo', 'InfoCLI', true)`, userID); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	if err := runCommand(ctx, []string{"migrate-crm-encryption", "--check"}, db, cipher, fixedPassword(""), &out); err == nil {
		t.Fatal("--check debía fallar con datos en claro")
	}

	out.Reset()
	if err := runCommand(ctx, []string{"migrate-crm-encryption", "--dry-run"}, db, cipher, fixedPassword(""), &out); err != nil {
		t.Fatalf("--dry-run falló: %v", err)
	}

	out.Reset()
	if err := runCommand(ctx, []string{"migrate-crm-encryption"}, db, cipher, fixedPassword(""), &out); err != nil {
		t.Fatalf("migrate-crm-encryption falló: %v", err)
	}
	output := out.String()
	for _, forbidden := range []string{"SecretoPersonaCLI", "AliasCLI", "InfoCLI", "MDEyMzQ1"} {
		if strings.Contains(output, forbidden) {
			t.Errorf("la salida del CLI filtró %q: %s", forbidden, output)
		}
	}

	out.Reset()
	if err := runCommand(ctx, []string{"migrate-crm-encryption", "--check"}, db, cipher, fixedPassword(""), &out); err != nil {
		t.Fatalf("--check tras migrar falló: %v\n%s", err, out.String())
	}
}
