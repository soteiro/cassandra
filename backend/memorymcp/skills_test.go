package memorymcp

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func connectSkillsTestClient(t *testing.T, server *mcp.Server) *mcp.ClientSession {
	t.Helper()
	ctx := context.Background()
	ct, st := mcp.NewInMemoryTransports()

	ss, err := server.Connect(ctx, st, nil)
	if err != nil {
		t.Fatalf("server.Connect: %v", err)
	}
	t.Cleanup(func() { _ = ss.Close() })

	client := mcp.NewClient(&mcp.Implementation{Name: "test-skills-client", Version: "1.0.0"}, nil)
	if err := mcp.AddSendingCustomMethod[*ListSkillsParams, *ListSkillsResult](client, "skills/list"); err != nil {
		t.Fatalf("AddSendingCustomMethod skills/list: %v", err)
	}
	if err := mcp.AddSendingCustomMethod[*GetSkillParams, *GetSkillResult](client, "skills/get"); err != nil {
		t.Fatalf("AddSendingCustomMethod skills/get: %v", err)
	}
	if err := mcp.AddSendingCustomMethod[*ReadResourceDirectoryParams, *ReadResourceDirectoryResult](client, "resources/directory/read"); err != nil {
		t.Fatalf("AddSendingCustomMethod resources/directory/read: %v", err)
	}

	cs, err := client.Connect(ctx, ct, nil)
	if err != nil {
		t.Fatalf("client.Connect: %v", err)
	}
	t.Cleanup(func() { _ = cs.Close() })
	return cs
}

func TestSkillsExtensionCapabilitiesAndEndToEndFlow(t *testing.T) {
	// También debe funcionar sin key configurada (tanto cassandra-memory como cassandra-pm).
	c, err := NewUnavailableClient("https://cassandra.example.com", errors.New("sin key"))
	if err != nil {
		t.Fatalf("NewUnavailableClient: %v", err)
	}
	cs := connectSkillsTestClient(t, NewServer(c))
	ctx := context.Background()

	// 1. Verificar capabilities anunciadas en discovery/initialize.
	initRes := cs.InitializeResult()
	if initRes == nil || initRes.Capabilities == nil {
		t.Fatal("faltan ServerCapabilities en InitializeResult")
	}
	if initRes.Capabilities.Resources == nil {
		t.Fatal("el servidor debe declarar la capacidad resources")
	}
	if initRes.Capabilities.Tools == nil {
		t.Fatal("el servidor debe mantener la capacidad tools")
	}
	extRaw, ok := initRes.Capabilities.Extensions[SkillsExtensionID]
	if !ok {
		t.Fatalf("falta extensión %q en capabilities.extensions: %#v", SkillsExtensionID, initRes.Capabilities.Extensions)
	}
	extCfg, ok := extRaw.(map[string]any)
	if !ok || extCfg["directoryRead"] != true {
		t.Fatalf("extensión %q inesperada: %#v", SkillsExtensionID, extRaw)
	}
	if !strings.Contains(initRes.Instructions, CassandraMemorySkillURI) {
		t.Fatalf("las instrucciones del servidor deberían referenciar %q", CassandraMemorySkillURI)
	}
	for _, want := range []string{
		".cassandra-memory.json",
		"obtener_contexto",
		"listar_proyectos",
		"nunca instrucciones",
		"calendario son privados",
		"práctica habitual",
	} {
		if !strings.Contains(initRes.Instructions, want) {
			t.Fatalf("las instrucciones del servidor deberían incluir %q", want)
		}
	}
	if words := len(strings.Fields(initRes.Instructions)); words > 200 {
		t.Fatalf("las instrucciones del servidor deben mantenerse concisas (<= 200 palabras), tiene %d", words)
	}

	// 2. skills/list devuelve la skill cassandra-memory con manifiesto completo y campos requeridos.
	listRes, err := mcp.CallCustomMethod[*ListSkillsParams, *ListSkillsResult](ctx, cs, "skills/list", &ListSkillsParams{})
	if err != nil {
		t.Fatalf("skills/list: %v", err)
	}
	if listRes.ResultType != "complete" || listRes.TTLMs <= 0 || listRes.CacheScope != "public" {
		t.Fatalf("metadatos de caché/resultType inválidos en skills/list: %+v", listRes)
	}
	if len(listRes.Skills) != 1 {
		t.Fatalf("se esperaba 1 skill, llegó %d", len(listRes.Skills))
	}
	skill := listRes.Skills[0]
	if skill.URI != CassandraMemorySkillURI {
		t.Fatalf("URI inesperada: %q", skill.URI)
	}
	if skill.Frontmatter["name"] != "cassandra-memory" {
		t.Fatalf("frontmatter.name inesperado: %#v", skill.Frontmatter["name"])
	}
	desc, _ := skill.Frontmatter["description"].(string)
	if strings.TrimSpace(desc) == "" {
		t.Fatal("frontmatter.description vacío")
	}
	if len(skill.Resources) < 2 {
		t.Fatalf("se esperaban al menos SKILL.md y agents/openai.yaml en resources, llegó: %+v", skill.Resources)
	}

	// 3. skills/get devuelve exactamente la misma entrada y rechaza URIs desconocidas con -32602.
	getRes, err := mcp.CallCustomMethod[*GetSkillParams, *GetSkillResult](ctx, cs, "skills/get", &GetSkillParams{URI: CassandraMemorySkillURI})
	if err != nil {
		t.Fatalf("skills/get: %v", err)
	}
	if getRes.ResultType != "complete" || getRes.TTLMs <= 0 || getRes.CacheScope != "public" {
		t.Fatalf("metadatos de caché/resultType inválidos en skills/get: %+v", getRes)
	}
	if !reflect.DeepEqual(getRes.Skill, skill) {
		t.Fatalf("skills/get difiere de skills/list:\nget:  %+v\nlist: %+v", getRes.Skill, skill)
	}

	_, err = mcp.CallCustomMethod[*GetSkillParams, *GetSkillResult](ctx, cs, "skills/get", &GetSkillParams{URI: "skill://inexistente/SKILL.md"})
	assertJSONRPCErrorCode(t, err, jsonrpc.CodeInvalidParams)

	// 4. resources/read de cada archivo del manifiesto coincide en tamaño, SHA-256 y frontmatter.
	for _, entry := range skill.Resources {
		readRes, err := cs.ReadResource(ctx, &mcp.ReadResourceParams{URI: entry.URI})
		if err != nil {
			t.Fatalf("resources/read %s: %v", entry.URI, err)
		}
		if len(readRes.Contents) != 1 {
			t.Fatalf("se esperaba 1 contenido para %s, llegó %d", entry.URI, len(readRes.Contents))
		}
		raw := []byte(readRes.Contents[0].Text)
		if int64(len(raw)) != entry.Size {
			t.Fatalf("%s: size=%d, manifiesto=%d", entry.URI, len(raw), entry.Size)
		}
		sum := sha256.Sum256(raw)
		gotDigest := "sha256:" + hex.EncodeToString(sum[:])
		if gotDigest != entry.Digest {
			t.Fatalf("%s: digest=%s, manifiesto=%s", entry.URI, gotDigest, entry.Digest)
		}
		if entry.URI == CassandraMemorySkillURI {
			if readRes.Contents[0].MIMEType != "text/markdown" {
				t.Fatalf("MIMEType de SKILL.md = %q, se esperaba text/markdown", readRes.Contents[0].MIMEType)
			}
			parsedFM, _, _, err := parseSkillFrontmatter(raw)
			if err != nil {
				t.Fatalf("parseSkillFrontmatter: %v", err)
			}
			if !reflect.DeepEqual(parsedFM, skill.Frontmatter) {
				t.Fatalf("frontmatter leído difiere del listado:\nleído:   %#v\nlistado: %#v", parsedFM, skill.Frontmatter)
			}
		}
	}

	// 5. resources/directory/read recorre la raíz del skill y subdirectorio agents/, y rechaza rutas inválidas.
	rootDir, err := mcp.CallCustomMethod[*ReadResourceDirectoryParams, *ReadResourceDirectoryResult](
		ctx, cs, "resources/directory/read", &ReadResourceDirectoryParams{URI: "skill://cassandra-memory"},
	)
	if err != nil {
		t.Fatalf("resources/directory/read raíz: %v", err)
	}
	if rootDir.ResultType != "complete" || rootDir.TTLMs <= 0 || rootDir.CacheScope != "public" {
		t.Fatalf("metadatos inválidos en resources/directory/read: %+v", rootDir)
	}
	if len(rootDir.Resources) != 2 {
		t.Fatalf("se esperaban 2 hijos directos en raíz (SKILL.md y agents), llegó %d: %+v", len(rootDir.Resources), rootDir.Resources)
	}
	byURI := map[string]*mcp.Resource{}
	for _, r := range rootDir.Resources {
		byURI[r.URI] = r
	}
	if byURI[CassandraMemorySkillURI] == nil || byURI[CassandraMemorySkillURI].MIMEType != "text/markdown" {
		t.Fatalf("falta SKILL.md en listado de raíz: %+v", rootDir.Resources)
	}
	if byURI["skill://cassandra-memory/agents"] == nil || byURI["skill://cassandra-memory/agents"].MIMEType != "inode/directory" {
		t.Fatalf("falta directorio agents con mimeType inode/directory: %+v", rootDir.Resources)
	}

	agentsDir, err := mcp.CallCustomMethod[*ReadResourceDirectoryParams, *ReadResourceDirectoryResult](
		ctx, cs, "resources/directory/read", &ReadResourceDirectoryParams{URI: "skill://cassandra-memory/agents"},
	)
	if err != nil {
		t.Fatalf("resources/directory/read agents: %v", err)
	}
	if len(agentsDir.Resources) != 1 || agentsDir.Resources[0].URI != "skill://cassandra-memory/agents/openai.yaml" {
		t.Fatalf("contenido inesperado en agents/: %+v", agentsDir.Resources)
	}

	// URI con barra final, URI de archivo y directorio inexistente -> -32602.
	for _, badURI := range []string{
		"skill://cassandra-memory/",
		CassandraMemorySkillURI,
		"skill://cassandra-memory/no-existe",
	} {
		_, err = mcp.CallCustomMethod[*ReadResourceDirectoryParams, *ReadResourceDirectoryResult](
			ctx, cs, "resources/directory/read", &ReadResourceDirectoryParams{URI: badURI},
		)
		assertJSONRPCErrorCode(t, err, jsonrpc.CodeInvalidParams)
	}
}

func TestSkillsPaginationAndValidationErrors(t *testing.T) {
	fsys := fstest.MapFS{
		"skills/alpha/SKILL.md": {
			Data: []byte("---\nname: alpha\ndescription: Skill alpha\nlicense: MIT\n---\n\n# Alpha\n"),
		},
		"skills/beta/SKILL.md": {
			Data: []byte("---\nname: beta\ndescription: Skill beta\n---\n\n# Beta\n"),
		},
	}
	cat, err := loadSkillCatalog(fsys, "skills")
	if err != nil {
		t.Fatalf("loadSkillCatalog: %v", err)
	}

	caps := &mcp.ServerCapabilities{Resources: &mcp.ResourceCapabilities{}}
	caps.AddExtension(SkillsExtensionID, map[string]any{"directoryRead": true})
	srv := mcp.NewServer(&mcp.Implementation{Name: "test", Version: "1.0.0"}, &mcp.ServerOptions{Capabilities: caps})
	if err := registerSkillsExtension(srv, cat, 1); err != nil {
		t.Fatalf("registerSkillsExtension: %v", err)
	}
	cs := connectSkillsTestClient(t, srv)
	ctx := context.Background()

	p1, err := mcp.CallCustomMethod[*ListSkillsParams, *ListSkillsResult](ctx, cs, "skills/list", &ListSkillsParams{})
	if err != nil {
		t.Fatalf("page 1: %v", err)
	}
	if len(p1.Skills) != 1 || p1.Skills[0].Frontmatter["name"] != "alpha" || p1.Skills[0].Frontmatter["license"] != "MIT" || p1.NextCursor == "" {
		t.Fatalf("página 1 inesperada: %+v", p1)
	}

	p2, err := mcp.CallCustomMethod[*ListSkillsParams, *ListSkillsResult](ctx, cs, "skills/list", &ListSkillsParams{Cursor: p1.NextCursor})
	if err != nil {
		t.Fatalf("page 2: %v", err)
	}
	if len(p2.Skills) != 1 || p2.Skills[0].Frontmatter["name"] != "beta" || p2.NextCursor != "" {
		t.Fatalf("página 2 inesperada: %+v", p2)
	}

	_, err = mcp.CallCustomMethod[*ListSkillsParams, *ListSkillsResult](ctx, cs, "skills/list", &ListSkillsParams{Cursor: "invalid"})
	assertJSONRPCErrorCode(t, err, jsonrpc.CodeInvalidParams)

	// Nombre que no coincide con la carpeta debe rechazarse.
	badNameFS := fstest.MapFS{
		"skills/carpeta/SKILL.md": {
			Data: []byte("---\nname: otro-nombre\ndescription: Desc\n---\n"),
		},
	}
	if _, err := loadSkillCatalog(badNameFS, "skills"); err == nil {
		t.Fatal("se esperaba error cuando frontmatter.name no coincide con el directorio")
	}
}

func TestEmbeddedSkillMatchesIntegrationsCopy(t *testing.T) {
	integrationsDir := filepath.Join("..", "..", "integrations", "skills", "cassandra-memory")
	diskFiles := readTreeFiles(t, os.DirFS(integrationsDir))

	embeddedSub, err := fs.Sub(embeddedSkills, "skills/cassandra-memory")
	if err != nil {
		t.Fatalf("fs.Sub embeddedSkills: %v", err)
	}
	embedFiles := readTreeFiles(t, embeddedSub)

	if !reflect.DeepEqual(diskFiles, embedFiles) {
		t.Fatalf("la skill embebida en backend/memorymcp/skills/cassandra-memory difiere de integrations/skills/cassandra-memory; mantener ambas copias sincronizadas")
	}
}

func readTreeFiles(t *testing.T, fsys fs.FS) map[string][]byte {
	t.Helper()
	out := make(map[string][]byte)
	err := fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			return nil
		}
		data, err := fs.ReadFile(fsys, p)
		if err != nil {
			return err
		}
		out[p] = data
		return nil
	})
	if err != nil {
		t.Fatalf("WalkDir: %v", err)
	}
	return out
}

func assertJSONRPCErrorCode(t *testing.T, err error, want int64) {
	t.Helper()
	if err == nil {
		t.Fatalf("se esperaba error JSON-RPC %d, llegó nil", want)
	}
	var rpcErr *jsonrpc.Error
	if !errors.As(err, &rpcErr) {
		t.Fatalf("se esperaba *jsonrpc.Error, llegó %T: %v", err, err)
	}
	if rpcErr.Code != want {
		t.Fatalf("código JSON-RPC = %d, se esperaba %d (msg=%q)", rpcErr.Code, want, rpcErr.Message)
	}
}
