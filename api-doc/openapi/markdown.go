package openapi

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/aarioai/aago-tool/api-doc/scan"
)

func writeMarkdown(path string, doc *Document, routes []scan.Route) error {
	sorted := append([]scan.Route(nil), routes...)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].Path == sorted[j].Path {
			return sorted[i].Method < sorted[j].Method
		}
		return sorted[i].Path < sorted[j].Path
	})

	var b strings.Builder
	b.WriteString("# ")
	b.WriteString(doc.Info.Title)
	b.WriteString(" API\n\n")
	b.WriteString(doc.Info.Description)
	b.WriteString("\n\n")
	b.WriteString("| Method | Path | Summary | Auth | Handler |\n")
	b.WriteString("|--------|------|---------|------|---------|\n")
	for _, r := range sorted {
		auth := ""
		if r.Auth {
			auth = "yes"
		}
		handler := r.HandlerMethod
		if r.HandlerFile != "" {
			handler = fmt.Sprintf("%s (`%s`)", r.HandlerMethod, r.HandlerFile)
		}
		fmt.Fprintf(&b, "| `%s` | `%s` | %s | %s | %s |\n",
			r.Method, r.Path, escapeMD(r.Summary), auth, escapeMD(handler))
	}
	b.WriteString("\n")

	for _, r := range sorted {
		fmt.Fprintf(&b, "## %s `%s`\n\n", r.Method, r.Path)
		if r.Summary != "" {
			b.WriteString(r.Summary)
			b.WriteString("\n\n")
		}
		if r.RawPath != r.Path {
			fmt.Fprintf(&b, "- AaGo pattern: `%s`\n", r.RawPath)
		}
		if r.HandlerPkg != "" {
			fmt.Fprintf(&b, "- Package: `%s`\n", r.HandlerPkg)
		}
		if r.HandlerMethod != "" {
			fmt.Fprintf(&b, "- Handler: `%s`\n", r.HandlerMethod)
		}
		if r.HandlerFile != "" {
			fmt.Fprintf(&b, "- Controller: `%s`\n", r.HandlerFile)
		}
		if r.Auth {
			b.WriteString("- Auth: required (bearer)\n")
		}
		b.WriteString("\n")

		pathQ := filterParams(r.Params, "path", "query")
		body := filterParams(r.Params, "body")
		if len(pathQ) > 0 {
			b.WriteString("### Parameters\n\n")
			b.WriteString("| In | Name | Type | Required | Pattern |\n")
			b.WriteString("|----|------|------|----------|--------|\n")
			for _, p := range pathQ {
				typ := p.Type
				if p.Format != "" {
					typ += "(" + p.Format + ")"
				}
				if p.Type == "array" && p.ItemType != "" {
					typ = "array<" + p.ItemType + ">"
				}
				req := "no"
				if p.Required {
					req = "yes"
				}
				fmt.Fprintf(&b, "| %s | `%s` | %s | %s | %s |\n",
					p.In, p.Name, typ, req, escapeMD(p.Pattern))
			}
			b.WriteString("\n")
		}
		if len(body) > 0 {
			b.WriteString("### Request body (JSON)\n\n")
			b.WriteString("| Name | Type | Required | Pattern |\n")
			b.WriteString("|------|------|----------|--------|\n")
			for _, p := range body {
				typ := p.Type
				if p.Format != "" {
					typ += "(" + p.Format + ")"
				}
				req := "no"
				if p.Required {
					req = "yes"
				}
				fmt.Fprintf(&b, "| `%s` | %s | %s | %s |\n",
					p.Name, typ, req, escapeMD(p.Pattern))
			}
			b.WriteString("\n")
		}
	}

	return os.WriteFile(path, []byte(b.String()), 0o644)
}

func filterParams(params []scan.Param, ins ...string) []scan.Param {
	set := map[string]struct{}{}
	for _, in := range ins {
		set[in] = struct{}{}
	}
	var out []scan.Param
	for _, p := range params {
		if _, ok := set[p.In]; ok {
			out = append(out, p)
		}
	}
	return out
}

func escapeMD(s string) string {
	s = strings.ReplaceAll(s, "|", "\\|")
	s = strings.ReplaceAll(s, "\n", " ")
	return s
}
