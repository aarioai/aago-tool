package scan

import (
	"strings"
	"unicode"
)

// FullRoute returns METHOD + path without host/port, e.g. "GET /v1/users/{uid}".
func FullRoute(method, path string) string {
	method = strings.TrimSpace(method)
	path = strings.TrimSpace(path)
	if path == "" {
		path = "/"
	}
	if method == "" {
		return path
	}
	return method + " " + path
}

// OperationIDFromRoute builds PascalCase (大写驼峰) operationId from METHOD + path (no slashes).
// Example: GET /v1/users/{uid:uint64} → GetV1UsersUid
func OperationIDFromRoute(method, path string) string {
	path = pathParamRE.ReplaceAllString(path, "$1")
	var parts []string
	if m := strings.TrimSpace(method); m != "" {
		parts = append(parts, strings.ToLower(m))
	}
	for _, seg := range strings.FieldsFunc(path, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}) {
		if seg != "" {
			parts = append(parts, seg)
		}
	}
	if len(parts) == 0 {
		return "Op"
	}
	var b strings.Builder
	for _, p := range parts {
		b.WriteString(exportCamel(p))
	}
	return b.String()
}

func exportCamel(s string) string {
	if s == "" {
		return s
	}
	runes := []rune(strings.ToLower(s))
	runes[0] = unicode.ToUpper(runes[0])
	return string(runes)
}

// FinalizeMeta sets Summary / OperationID after scan + controller enrich.
func FinalizeMeta(r *Route) {
	if strings.TrimSpace(r.Summary) == "" {
		path := strings.TrimSpace(r.Path)
		if path == "" {
			path = "/"
		}
		r.Summary = path // path only; do not prefix HTTP method
	}
	r.OperationID = OperationIDFromRoute(r.Method, r.Path)
}
