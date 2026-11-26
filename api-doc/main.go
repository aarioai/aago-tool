package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/aarioai/aago-tool/api-doc/generate"
)

func main() {
	project := flag.String("project", ".", "project root (directory containing go.mod / router)")
	router := flag.String("router", "router", "router directory relative to project root")
	out := flag.String("out", "doc/api", "output directory relative to project root (absolute path also OK)")
	title := flag.String("title", "", "OpenAPI info.title (default: module path or directory name)")
	version := flag.String("version", "1.0.0", "OpenAPI info.version")
	server := flag.String("server", "/", "OpenAPI servers[0].url")
	flag.Parse()

	projectRoot, err := filepath.Abs(*project)
	if err != nil {
		fatal(err)
	}
	outDir := *out
	if !filepath.IsAbs(outDir) {
		outDir = filepath.Join(projectRoot, outDir)
	}

	cfg := generate.Config{
		ProjectRoot: projectRoot,
		RouterDir:   filepath.Join(projectRoot, *router),
		OutDir:      outDir,
		Title:       strings.TrimSpace(*title),
		Version:     strings.TrimSpace(*version),
		ServerURL:   strings.TrimSpace(*server),
	}

	result, err := generate.Run(cfg)
	if err != nil {
		fatal(err)
	}

	fmt.Printf("scanned %d routes → %s\n", result.RouteCount, result.OutDir)
	for _, f := range result.Files {
		fmt.Printf("  wrote %s\n", f)
	}
}

func fatal(err error) {
	fmt.Fprintf(os.Stderr, "api-doc: %v\n", err)
	os.Exit(1)
}
