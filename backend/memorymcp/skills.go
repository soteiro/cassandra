package memorymcp

import (
	"bytes"
	"context"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"mime"
	"path"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"gopkg.in/yaml.v3"
)

const (
	// SkillsExtensionID identifica la extensión oficial Skills over MCP (SEP-2640).
	SkillsExtensionID = "io.modelcontextprotocol/skills"
	// CassandraMemorySkillURI es la URI del SKILL.md embebido servido por el conector.
	CassandraMemorySkillURI = "skill://cassandra-memory/SKILL.md"

	skillScheme           = "skill"
	skillFileName         = "SKILL.md"
	directoryMIMEType     = "inode/directory"
	skillCacheTTLMs       = 300000
	skillCacheScope       = "public"
	skillsResultComplete  = "complete"
	defaultSkillsPageSize = 50
	maxSkillFiles         = 512
	maxSkillTotalBytes    = 16 * 1024 * 1024
)

//go:embed skills
var embeddedSkills embed.FS

// SkillResource describe un archivo dentro del manifiesto de un skill.
type SkillResource struct {
	URI    string `json:"uri"`
	Digest string `json:"digest"`
	Size   int64  `json:"size"`
}

// SkillEntry representa una entrada devuelta por skills/list y skills/get.
type SkillEntry struct {
	URI         string          `json:"uri"`
	Frontmatter map[string]any  `json:"frontmatter"`
	Resources   []SkillResource `json:"resources"`
}

// ListSkillsParams son los parámetros de skills/list.
type ListSkillsParams struct {
	mcp.ParamsBase
	Cursor string `json:"cursor,omitempty"`
}

// ListSkillsResult es el resultado de skills/list conforme a SEP-2640.
type ListSkillsResult struct {
	mcp.ResultBase
	mcp.Cacheable
	ResultType string       `json:"resultType"`
	Skills     []SkillEntry `json:"skills"`
	NextCursor string       `json:"nextCursor,omitempty"`
}

// GetSkillParams son los parámetros de skills/get.
type GetSkillParams struct {
	mcp.ParamsBase
	URI string `json:"uri"`
}

// GetSkillResult es el resultado de skills/get conforme a SEP-2640.
type GetSkillResult struct {
	mcp.ResultBase
	mcp.Cacheable
	ResultType string     `json:"resultType"`
	Skill      SkillEntry `json:"skill"`
}

// ReadResourceDirectoryParams son los parámetros de resources/directory/read.
type ReadResourceDirectoryParams struct {
	mcp.ParamsBase
	URI    string `json:"uri"`
	Cursor string `json:"cursor,omitempty"`
}

// ReadResourceDirectoryResult es el resultado de resources/directory/read conforme a SEP-2640.
type ReadResourceDirectoryResult struct {
	mcp.ResultBase
	mcp.Cacheable
	ResultType string          `json:"resultType"`
	Resources  []*mcp.Resource `json:"resources"`
	NextCursor string          `json:"nextCursor,omitempty"`
}

type skillFile struct {
	uri         string
	name        string
	description string
	mimeType    string
	data        []byte
}

type skillCatalog struct {
	skills []SkillEntry
	byURI  map[string]SkillEntry
	files  []skillFile
	dirs   map[string][]*mcp.Resource
}

func loadSkillCatalog(fsys fs.FS, root string) (*skillCatalog, error) {
	sub, err := fs.Sub(fsys, root)
	if err != nil {
		return nil, fmt.Errorf("abrir raíz de skills %q: %w", root, err)
	}

	var skillDirs []string
	err = fs.WalkDir(sub, ".", func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if !d.IsDir() && path.Base(p) == skillFileName {
			dir := path.Dir(p)
			if dir == "." {
				return errors.New("SKILL.md debe vivir dentro de un directorio con el nombre del skill")
			}
			skillDirs = append(skillDirs, dir)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("explorar skills: %w", err)
	}
	sort.Strings(skillDirs)

	cat := &skillCatalog{
		skills: make([]SkillEntry, 0, len(skillDirs)),
		byURI:  make(map[string]SkillEntry, len(skillDirs)),
		dirs:   make(map[string][]*mcp.Resource),
	}
	seenFiles := make(map[string]struct{})
	dirChildren := make(map[string]map[string]*mcp.Resource)

	addDirChild := func(dirURI string, child *mcp.Resource) {
		if dirChildren[dirURI] == nil {
			dirChildren[dirURI] = make(map[string]*mcp.Resource)
		}
		dirChildren[dirURI][child.URI] = child
	}

	for _, skillPath := range skillDirs {
		skillMDPath := path.Join(skillPath, skillFileName)
		skillMDBytes, err := fs.ReadFile(sub, skillMDPath)
		if err != nil {
			return nil, fmt.Errorf("leer %s: %w", skillMDPath, err)
		}
		fm, name, description, err := parseSkillFrontmatter(skillMDBytes)
		if err != nil {
			return nil, fmt.Errorf("frontmatter de %s: %w", skillMDPath, err)
		}
		if path.Base(skillPath) != name {
			return nil, fmt.Errorf("el directorio %q no coincide con frontmatter.name %q", skillPath, name)
		}

		skillURI := skillFileURI(skillPath, skillFileName)
		skillRootURI := skillDirURI(skillPath)
		if dirChildren[skillRootURI] == nil {
			dirChildren[skillRootURI] = make(map[string]*mcp.Resource)
		}

		var relFiles []string
		err = fs.WalkDir(sub, skillPath, func(p string, d fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if p == skillPath {
				return nil
			}
			rel := strings.TrimPrefix(p, skillPath+"/")
			parentRel := path.Dir(rel)
			parentURI := skillRootURI
			if parentRel != "." {
				parentURI = skillFileURI(skillPath, parentRel)
			}
			if d.IsDir() {
				childURI := skillFileURI(skillPath, rel)
				if dirChildren[childURI] == nil {
					dirChildren[childURI] = make(map[string]*mcp.Resource)
				}
				addDirChild(parentURI, &mcp.Resource{
					URI:      childURI,
					Name:     path.Base(rel),
					MIMEType: directoryMIMEType,
				})
				return nil
			}
			relFiles = append(relFiles, rel)
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("recorrer skill %q: %w", skillPath, err)
		}

		sort.Slice(relFiles, func(i, j int) bool {
			if relFiles[i] == skillFileName {
				return true
			}
			if relFiles[j] == skillFileName {
				return false
			}
			return relFiles[i] < relFiles[j]
		})

		if len(relFiles) > maxSkillFiles {
			return nil, fmt.Errorf("el skill %q supera el límite de %d archivos", skillPath, maxSkillFiles)
		}

		manifest := make([]SkillResource, 0, len(relFiles))
		var totalBytes int64
		for _, rel := range relFiles {
			fullPath := path.Join(skillPath, rel)
			data, err := fs.ReadFile(sub, fullPath)
			if err != nil {
				return nil, fmt.Errorf("leer recurso %s: %w", fullPath, err)
			}
			size := int64(len(data))
			totalBytes += size
			if totalBytes > maxSkillTotalBytes {
				return nil, fmt.Errorf("el skill %q supera el límite de %d bytes", skillPath, maxSkillTotalBytes)
			}
			sum := sha256.Sum256(data)
			uri := skillFileURI(skillPath, rel)
			mimeType := detectSkillMIMEType(rel, data)

			manifest = append(manifest, SkillResource{
				URI:    uri,
				Digest: "sha256:" + hex.EncodeToString(sum[:]),
				Size:   size,
			})

			parentRel := path.Dir(rel)
			parentURI := skillRootURI
			if parentRel != "." {
				parentURI = skillFileURI(skillPath, parentRel)
			}
			addDirChild(parentURI, &mcp.Resource{
				URI:      uri,
				Name:     path.Base(rel),
				MIMEType: mimeType,
			})

			if _, dup := seenFiles[uri]; !dup {
				seenFiles[uri] = struct{}{}
				sf := skillFile{
					uri:      uri,
					name:     path.Base(rel),
					mimeType: mimeType,
					data:     data,
				}
				if rel == skillFileName {
					sf.name = name
					sf.description = description
					sf.mimeType = "text/markdown"
				}
				cat.files = append(cat.files, sf)
			}
		}

		entry := SkillEntry{
			URI:         skillURI,
			Frontmatter: fm,
			Resources:   manifest,
		}
		cat.skills = append(cat.skills, entry)
		cat.byURI[skillURI] = entry
	}

	sort.Slice(cat.skills, func(i, j int) bool {
		return cat.skills[i].URI < cat.skills[j].URI
	})

	for dirURI, childrenMap := range dirChildren {
		children := make([]*mcp.Resource, 0, len(childrenMap))
		for _, child := range childrenMap {
			children = append(children, child)
		}
		sort.Slice(children, func(i, j int) bool {
			return children[i].URI < children[j].URI
		})
		cat.dirs[dirURI] = children
	}

	return cat, nil
}

func skillDirURI(skillPath string) string {
	return skillScheme + "://" + skillPath
}

func skillFileURI(skillPath, relPath string) string {
	return skillScheme + "://" + skillPath + "/" + relPath
}

func detectSkillMIMEType(relPath string, data []byte) string {
	switch strings.ToLower(path.Ext(relPath)) {
	case ".md":
		return "text/markdown"
	case ".yaml", ".yml":
		return "application/yaml"
	case ".json":
		return "application/json"
	case ".txt":
		return "text/plain"
	}
	if ext := path.Ext(relPath); ext != "" {
		if detected := mime.TypeByExtension(ext); detected != "" {
			if semi := strings.IndexByte(detected, ';'); semi >= 0 {
				return strings.TrimSpace(detected[:semi])
			}
			return detected
		}
	}
	if utf8.Valid(data) {
		return "text/plain"
	}
	return "application/octet-stream"
}

func parseSkillFrontmatter(raw []byte) (map[string]any, string, string, error) {
	var rest []byte
	switch {
	case bytes.HasPrefix(raw, []byte("---\n")):
		rest = raw[4:]
	case bytes.HasPrefix(raw, []byte("---\r\n")):
		rest = raw[5:]
	default:
		return nil, "", "", errors.New("SKILL.md debe comenzar con delimitador YAML '---'")
	}

	var fmBytes []byte
	offset := 0
	found := false
	for offset < len(rest) {
		lineEnd := bytes.IndexByte(rest[offset:], '\n')
		var line []byte
		nextOffset := len(rest)
		if lineEnd >= 0 {
			line = rest[offset : offset+lineEnd]
			nextOffset = offset + lineEnd + 1
		} else {
			line = rest[offset:]
		}
		trimmed := bytes.TrimSuffix(line, []byte{'\r'})
		if bytes.Equal(trimmed, []byte("---")) {
			fmBytes = rest[:offset]
			found = true
			break
		}
		offset = nextOffset
	}
	if !found {
		return nil, "", "", errors.New("falta delimitador de cierre '---' en el frontmatter YAML")
	}

	var fm map[string]any
	if err := yaml.Unmarshal(fmBytes, &fm); err != nil {
		return nil, "", "", fmt.Errorf("YAML inválido: %w", err)
	}
	if fm == nil {
		return nil, "", "", errors.New("frontmatter vacío")
	}
	name, ok := fm["name"].(string)
	if !ok || strings.TrimSpace(name) == "" {
		return nil, "", "", errors.New("frontmatter.name es obligatorio y debe ser texto")
	}
	description, ok := fm["description"].(string)
	if !ok || strings.TrimSpace(description) == "" {
		return nil, "", "", errors.New("frontmatter.description es obligatorio y debe ser texto")
	}
	return fm, name, description, nil
}

func registerSkillsExtension(s *mcp.Server, cat *skillCatalog, pageSize int) error {
	if pageSize <= 0 {
		pageSize = defaultSkillsPageSize
	}

	for _, f := range cat.files {
		file := f
		res := &mcp.Resource{
			URI:         file.uri,
			Name:        file.name,
			Description: file.description,
			MIMEType:    file.mimeType,
		}
		s.AddResource(res, func(_ context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
			contents := &mcp.ResourceContents{
				URI:      req.Params.URI,
				MIMEType: file.mimeType,
			}
			if utf8.Valid(file.data) {
				contents.Text = string(file.data)
			} else {
				contents.Blob = append([]byte(nil), file.data...)
			}
			return &mcp.ReadResourceResult{
				Cacheable: mcp.Cacheable{
					TTLMs:      skillCacheTTLMs,
					CacheScope: skillCacheScope,
				},
				Contents: []*mcp.ResourceContents{contents},
			}, nil
		})
	}

	if err := mcp.AddReceivingCustomMethod(s, "skills/list",
		func(_ context.Context, _ *mcp.ServerSession, params *ListSkillsParams) (*ListSkillsResult, error) {
			cursor := ""
			if params != nil {
				cursor = params.Cursor
			}
			start, err := parseCursor(cursor, len(cat.skills))
			if err != nil {
				return nil, err
			}
			end := start + pageSize
			if end > len(cat.skills) {
				end = len(cat.skills)
			}
			page := make([]SkillEntry, 0, end-start)
			for _, entry := range cat.skills[start:end] {
				page = append(page, cloneSkillEntry(entry))
			}
			nextCursor := ""
			if end < len(cat.skills) {
				nextCursor = strconv.Itoa(end)
			}
			return &ListSkillsResult{
				Cacheable: mcp.Cacheable{
					TTLMs:      skillCacheTTLMs,
					CacheScope: skillCacheScope,
				},
				ResultType: skillsResultComplete,
				Skills:     page,
				NextCursor: nextCursor,
			}, nil
		}); err != nil {
		return err
	}

	if err := mcp.AddReceivingCustomMethod(s, "skills/get",
		func(_ context.Context, _ *mcp.ServerSession, params *GetSkillParams) (*GetSkillResult, error) {
			if params == nil || strings.TrimSpace(params.URI) == "" {
				return nil, &jsonrpc.Error{Code: jsonrpc.CodeInvalidParams, Message: "uri is required"}
			}
			entry, ok := cat.byURI[params.URI]
			if !ok {
				return nil, &jsonrpc.Error{Code: jsonrpc.CodeInvalidParams, Message: fmt.Sprintf("unknown skill: %s", params.URI)}
			}
			return &GetSkillResult{
				Cacheable: mcp.Cacheable{
					TTLMs:      skillCacheTTLMs,
					CacheScope: skillCacheScope,
				},
				ResultType: skillsResultComplete,
				Skill:      cloneSkillEntry(entry),
			}, nil
		}); err != nil {
		return err
	}

	if err := mcp.AddReceivingCustomMethod(s, "resources/directory/read",
		func(_ context.Context, _ *mcp.ServerSession, params *ReadResourceDirectoryParams) (*ReadResourceDirectoryResult, error) {
			if params == nil || strings.TrimSpace(params.URI) == "" || strings.HasSuffix(params.URI, "/") {
				return nil, &jsonrpc.Error{Code: jsonrpc.CodeInvalidParams, Message: "invalid directory uri"}
			}
			children, ok := cat.dirs[params.URI]
			if !ok {
				return nil, &jsonrpc.Error{Code: jsonrpc.CodeInvalidParams, Message: fmt.Sprintf("unknown directory: %s", params.URI)}
			}
			start, err := parseCursor(params.Cursor, len(children))
			if err != nil {
				return nil, err
			}
			end := start + pageSize
			if end > len(children) {
				end = len(children)
			}
			page := make([]*mcp.Resource, 0, end-start)
			for _, child := range children[start:end] {
				cp := *child
				page = append(page, &cp)
			}
			nextCursor := ""
			if end < len(children) {
				nextCursor = strconv.Itoa(end)
			}
			return &ReadResourceDirectoryResult{
				Cacheable: mcp.Cacheable{
					TTLMs:      skillCacheTTLMs,
					CacheScope: skillCacheScope,
				},
				ResultType: skillsResultComplete,
				Resources:  page,
				NextCursor: nextCursor,
			}, nil
		}); err != nil {
		return err
	}

	return nil
}

func parseCursor(cursor string, total int) (int, error) {
	if cursor == "" {
		return 0, nil
	}
	offset, err := strconv.Atoi(cursor)
	if err != nil || offset < 0 || offset >= total {
		return 0, &jsonrpc.Error{Code: jsonrpc.CodeInvalidParams, Message: "invalid cursor"}
	}
	return offset, nil
}

func cloneSkillEntry(e SkillEntry) SkillEntry {
	fm := make(map[string]any, len(e.Frontmatter))
	for k, v := range e.Frontmatter {
		fm[k] = v
	}
	resources := make([]SkillResource, len(e.Resources))
	copy(resources, e.Resources)
	return SkillEntry{
		URI:         e.URI,
		Frontmatter: fm,
		Resources:   resources,
	}
}

func mustLoadEmbeddedSkills() *skillCatalog {
	cat, err := loadSkillCatalog(embeddedSkills, "skills")
	if err != nil {
		panic(fmt.Sprintf("skills embebidas inválidas: %v", err))
	}
	return cat
}
