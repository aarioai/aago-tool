package openapi

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"

	"github.com/aarioai/aago-tool/api-doc/scan"
)

// WriteAll writes openapi.yaml, openapi.json, swagger.json, and api.md.
func WriteAll(outDir string, doc *Document, routes []scan.Route) ([]string, error) {
	sort.Slice(doc.Tags, func(i, j int) bool { return doc.Tags[i].Name < doc.Tags[j].Name })

	var written []string

	yamlPath := filepath.Join(outDir, "openapi.yaml")
	if err := writeYAML(yamlPath, doc); err != nil {
		return written, err
	}
	written = append(written, yamlPath)

	jsonPath := filepath.Join(outDir, "openapi.json")
	if err := writeJSON(jsonPath, doc); err != nil {
		return written, err
	}
	written = append(written, jsonPath)

	// Swagger UI 3+ consumes OpenAPI 3; keep swagger.json as an OAS3 alias.
	swaggerPath := filepath.Join(outDir, "swagger.json")
	if err := writeJSON(swaggerPath, doc); err != nil {
		return written, err
	}
	written = append(written, swaggerPath)

	mdPath := filepath.Join(outDir, "api.md")
	if err := writeMarkdown(mdPath, doc, routes); err != nil {
		return written, err
	}
	written = append(written, mdPath)

	return written, nil
}

func writeJSON(path string, doc *Document) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	return enc.Encode(doc)
}
