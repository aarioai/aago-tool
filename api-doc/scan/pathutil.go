package scan

import (
	"regexp"
	"strings"
)

var pathParamRE = regexp.MustCompile(`\{([A-Za-z_][A-Za-z0-9_]*)(?::([^}]+))?\}`)

func joinURL(parts ...string) string {
	var b strings.Builder
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" || p == "/" {
			continue
		}
		if !strings.HasPrefix(p, "/") {
			p = "/" + p
		}
		b.WriteString(strings.TrimRight(p, "/"))
	}
	s := b.String()
	if s == "" {
		return "/"
	}
	return s
}

func openAPIPath(raw string) string {
	return pathParamRE.ReplaceAllString(raw, `{$1}`)
}

func pathParamsFromPattern(raw string) []Param {
	matches := pathParamRE.FindAllStringSubmatch(raw, -1)
	if len(matches) == 0 {
		return nil
	}
	out := make([]Param, 0, len(matches))
	seen := map[string]struct{}{}
	for _, m := range matches {
		name := m[1]
		if _, ok := seen[name]; ok {
			continue
		}
		seen[name] = struct{}{}
		typ, format := mapAaGoType(m[2])
		out = append(out, Param{
			Name:     name,
			In:       "path",
			Type:     typ,
			Format:   format,
			Required: true,
		})
	}
	return out
}

func mapAaGoType(t string) (typ, format string) {
	t = strings.TrimSpace(t)
	if t == "" {
		return "string", ""
	}
	switch t {
	case "bool":
		return "boolean", ""
	case "string", "alphabetical", "email", "mail", "uuid", "weekday":
		if t == "uuid" {
			return "string", "uuid"
		}
		if t == "email" || t == "mail" {
			return "string", "email"
		}
		return "string", ""
	case "float", "float32", "float64":
		return "number", "double"
	case "int", "int8", "int16", "int32":
		return "integer", "int32"
	case "int64":
		return "integer", "int64"
	case "uint", "uint8", "uint16", "uint32":
		return "integer", "int32"
	case "uint64":
		return "integer", "int64"
	default:
		if strings.HasPrefix(t, "int") || strings.HasPrefix(t, "uint") {
			return "integer", "int64"
		}
		return "string", ""
	}
}

func pathParamNames(raw string) map[string]struct{} {
	out := map[string]struct{}{}
	for _, m := range pathParamRE.FindAllStringSubmatch(raw, -1) {
		out[m[1]] = struct{}{}
	}
	return out
}
