package generate

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/aarioai/aago-tool/api-doc/openapi"
	"github.com/aarioai/aago-tool/api-doc/scan"
)

// Config controls documentation generation for one project.
type Config struct {
	ProjectRoot string
	RouterDir   string
	OutDir      string
	Title       string
	Version     string
	ServerURL   string
}

// Result summarizes generated artifacts.
type Result struct {
	OutDir     string
	RouteCount int
	Files      []string
}

// Run scans router + controllers and writes OpenAPI / Swagger / Markdown.
func Run(cfg Config) (*Result, error) {
	if cfg.ProjectRoot == "" {
		return nil, fmt.Errorf("project root is required")
	}
	if st, err := os.Stat(cfg.RouterDir); err != nil || !st.IsDir() {
		return nil, fmt.Errorf("router dir not found: %s", cfg.RouterDir)
	}
	if cfg.OutDir == "" {
		cfg.OutDir = filepath.Join(cfg.ProjectRoot, "doc", "api")
	}
	if cfg.Version == "" {
		cfg.Version = "1.0.0"
	}
	if cfg.ServerURL == "" {
		cfg.ServerURL = "/"
	}
	if cfg.Title == "" {
		cfg.Title = defaultTitle(cfg.ProjectRoot)
	}

	routes, err := scan.Project(cfg.ProjectRoot, cfg.RouterDir)
	if err != nil {
		return nil, err
	}
	if len(routes) == 0 {
		return nil, fmt.Errorf("no HTTP routes found under %s", cfg.RouterDir)
	}

	doc := openapi.FromRoutes(routes, openapi.Meta{
		Title:     cfg.Title,
		Version:   cfg.Version,
		ServerURL: cfg.ServerURL,
	})

	if err := os.MkdirAll(cfg.OutDir, 0o755); err != nil {
		return nil, err
	}

	files, err := openapi.WriteAll(cfg.OutDir, doc, routes)
	if err != nil {
		return nil, err
	}

	return &Result{
		OutDir:     cfg.OutDir,
		RouteCount: len(routes),
		Files:      files,
	}, nil
}

func defaultTitle(projectRoot string) string {
	mod, err := scan.ModulePath(projectRoot)
	if err == nil && mod != "" {
		parts := strings.Split(mod, "/")
		return parts[len(parts)-1]
	}
	return filepath.Base(projectRoot)
}
