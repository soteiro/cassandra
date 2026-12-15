package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"time"

	"cassandra/internal/admin"
	"cassandra/internal/crmcrypto"
	"cassandra/internal/crmmigrate"
	"cassandra/internal/demo"
	"cassandra/repository"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/term"
)

const cliUsage = `Uso:
  cassandra-app                                   inicia el servidor
  cassandra-app create-user --email E --nombre N [--alias A]
  cassandra-app reset-password --email E
  cassandra-app seed-demo --email E           datos de ejemplo en una base vacía (QA)
  cassandra-app migrate-crm-encryption [--dry-run] [--rotate] [--check] [--batch-size N]
  cassandra-app version

La contraseña se pide por la terminal (sin mostrarla). En scripts puede
entregarse por stdin: echo "$PASS" | cassandra-app create-user ...
`

// passwordPrompt pide una contraseña; confirm indica si se pide dos veces.
type passwordPrompt func(confirm bool) (string, error)

// runCommand ejecuta un subcomando de administración.
func runCommand(ctx context.Context, args []string, db *pgxpool.Pool, crmCipher *crmcrypto.Cipher, readPassword passwordPrompt, out io.Writer) error {
	users := repository.NewUserRepository(db, crmCipher)
	switch args[0] {
	case "create-user":
		fs := flag.NewFlagSet("create-user", flag.ContinueOnError)
		fs.SetOutput(out)
		email := fs.String("email", "", "email con el que iniciará sesión")
		nombre := fs.String("nombre", "", "nombre visible")
		alias := fs.String("alias", "", "alias (opcional)")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		password, err := readPassword(true)
		if err != nil {
			return err
		}
		user, err := admin.CreateUser(ctx, users, admin.NewUser{Nombre: *nombre, Alias: *alias, Email: *email, Password: password})
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "Usuario creado: %s (id %d)\n", user.Email, user.ID)
		return nil

	case "reset-password":
		fs := flag.NewFlagSet("reset-password", flag.ContinueOnError)
		fs.SetOutput(out)
		email := fs.String("email", "", "email del usuario")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		password, err := readPassword(true)
		if err != nil {
			return err
		}
		if err := admin.ResetPassword(ctx, users, *email, password); err != nil {
			return err
		}
		fmt.Fprintf(out, "Contraseña actualizada para %s\n", strings.ToLower(strings.TrimSpace(*email)))
		return nil

	case "seed-demo":
		fs := flag.NewFlagSet("seed-demo", flag.ContinueOnError)
		fs.SetOutput(out)
		email := fs.String("email", "", "email del usuario demo")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		password, err := readPassword(false)
		if err != nil {
			return err
		}
		sum, err := demo.Seed(ctx, db, crmCipher, *email, password, time.Now())
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "Datos demo creados para %s: %d proyectos, %d tareas, %d personas, %d movimientos\n",
			sum.Email, sum.Proyectos, sum.Tareas, sum.Personas, sum.Movimientos)
		return nil

	case "migrate-crm-encryption":
		fs := flag.NewFlagSet("migrate-crm-encryption", flag.ContinueOnError)
		fs.SetOutput(out)
		dryRun := fs.Bool("dry-run", false, "simular sin modificar la base de datos")
		rotate := fs.Bool("rotate", false, "re-cifrar registros cuya llave difiera de la llave activa")
		check := fs.Bool("check", false, "verificar en solo lectura que no queden datos del CRM sin cifrar")
		batchSize := fs.Int("batch-size", crmmigrate.DefaultBatchSize, "tamaño de lote por transacción")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		report, err := crmmigrate.Run(ctx, db, crmCipher, crmmigrate.Options{
			DryRun:    *dryRun,
			Rotate:    *rotate,
			Check:     *check,
			BatchSize: *batchSize,
		})
		if report != nil {
			modo := "migrate"
			switch {
			case report.Check:
				modo = "check"
			case report.DryRun && report.Rotate:
				modo = "dry-run+rotate"
			case report.DryRun:
				modo = "dry-run"
			case report.Rotate:
				modo = "rotate"
			}
			fmt.Fprintf(out, "CRM encryption (%s) | active_key=%s | loaded_keys=%s\n",
				modo, report.ActiveKeyID, strings.Join(report.LoadedKeyIDs, ","))
			for _, item := range []struct {
				name string
				s    crmmigrate.TableStats
			}{
				{"persona", report.Persona},
				{"interacciones", report.Interacciones},
				{"reflexiones", report.Reflexiones},
			} {
				fmt.Fprintf(out, "  %-14s scanned=%d updated=%d encrypted=%d rotated=%d already_ok=%d plaintext=%d empty=%d\n",
					item.name, item.s.Scanned, item.s.RowsUpdated, item.s.FieldsEncrypted,
					item.s.FieldsRotated, item.s.FieldsAlreadyOK, item.s.FieldsPlaintext, item.s.FieldsEmptyOrNil)
			}
			fmt.Fprintf(out, "  eventos_persona_en_claro=%d\n", report.EventosPersonaConClaro)
		}
		return err

	default:
		fmt.Fprint(out, cliUsage)
		return fmt.Errorf("subcomando desconocido: %q", args[0])
	}
}

// terminalPassword lee la contraseña sin eco si stdin es una terminal, o una línea de stdin si no.
func terminalPassword(confirm bool) (string, error) {
	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) {
		line, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return "", err
		}
		return strings.TrimRight(line, "\r\n"), nil
	}

	read := func(prompt string) (string, error) {
		fmt.Fprint(os.Stderr, prompt)
		b, err := term.ReadPassword(fd)
		fmt.Fprintln(os.Stderr)
		return string(b), err
	}
	password, err := read("Contraseña: ")
	if err != nil || !confirm {
		return password, err
	}
	again, err := read("Repite la contraseña: ")
	if err != nil {
		return "", err
	}
	if password != again {
		return "", errors.New("las contraseñas no coinciden")
	}
	return password, nil
}
