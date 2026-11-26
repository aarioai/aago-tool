package scan

import (
	"go/ast"
	"strings"
)

func extractParams(body *ast.BlockStmt, pathNames map[string]struct{}) []Param {
	if body == nil {
		return nil
	}
	var out []Param
	seen := map[string]struct{}{}

	add := func(p Param) {
		key := p.In + ":" + p.Name
		if _, ok := seen[key]; ok {
			return
		}
		seen[key] = struct{}{}
		out = append(out, p)
	}

	ast.Inspect(body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		name, recv := callMethod(call)
		if name == "" {
			return true
		}

		// ctx.QueryAtype.Paging() / BodyAtype...
		if (recv == "QueryAtype" || recv == "queryAtype") && (name == "Paging" || name == "PagingWithSize" || name == "PagingWithFirstPageEnd") {
			for _, p := range pagingParams() {
				add(p)
			}
			return true
		}

		in := ""
		switch {
		case strings.HasPrefix(name, "Query") || recv == "QueryAtype":
			in = "query"
		case strings.HasPrefix(name, "Body") || recv == "BodyAtype":
			in = "body"
		default:
			return true
		}

		// Sex / specialized helpers: first arg is field name
		if name == "Sex" || name == "Paging" {
			if name == "Sex" {
				field, _ := stringLit(call.Args[0])
				if field == "" {
					field = "sex"
				}
				req := requiredFromArgs(call.Args[1:])
				loc := in
				if _, ok := pathNames[field]; ok {
					loc = "path"
				}
				add(Param{Name: field, In: loc, Type: "integer", Format: "int32", Required: req, Description: "sex enum"})
			}
			return true
		}

		if len(call.Args) == 0 {
			return true
		}
		field, ok := stringLit(call.Args[0])
		if !ok || field == "" {
			return true
		}

		loc := in
		if _, isPath := pathNames[field]; isPath {
			loc = "path"
		}

		typ, format, isArray, itemType := inferTypeFromMethod(name)
		req := true
		pattern := ""

		switch {
		case name == "BodyString" || name == "QueryString" || name == "QueryWildString":
			req, pattern = stringPatterns(call.Args[1:])
		case strings.HasSuffix(name, "s") && !strings.HasSuffix(name, "Bytes") && name != "QueryStrings" && name != "BodyStrings":
			// QueryUint64s(name, required, allowZero)
			if len(call.Args) >= 2 {
				req = boolLitDefault(call.Args[1], true)
			}
		default:
			req = requiredFromArgs(call.Args[1:])
		}

		p := Param{
			Name:     field,
			In:       loc,
			Type:     typ,
			Format:   format,
			Required: req,
			Pattern:  pattern,
		}
		if isArray {
			p.Type = "array"
			p.ItemType = itemType
			if itemType == "" {
				p.ItemType = "string"
			}
		}
		add(p)
		return true
	})
	return out
}

func callMethod(call *ast.CallExpr) (method, recv string) {
	switch fun := call.Fun.(type) {
	case *ast.SelectorExpr:
		method = fun.Sel.Name
		switch x := fun.X.(type) {
		case *ast.Ident:
			recv = x.Name
		case *ast.SelectorExpr:
			// ctx.QueryAtype.Paging
			recv = x.Sel.Name
		}
		return method, recv
	default:
		return "", ""
	}
}

func pagingParams() []Param {
	return []Param{
		{Name: "page", In: "query", Type: "integer", Format: "int32", Required: false, Description: "page number"},
		{Name: "page_size", In: "query", Type: "integer", Format: "int32", Required: false, Description: "page size"},
		{Name: "page_end", In: "query", Type: "integer", Format: "int32", Required: false, Description: "optional page end"},
	}
}

func inferTypeFromMethod(name string) (typ, format string, isArray bool, itemType string) {
	n := name
	if strings.HasPrefix(n, "Query") {
		n = strings.TrimPrefix(n, "Query")
	} else if strings.HasPrefix(n, "Body") {
		n = strings.TrimPrefix(n, "Body")
	}
	if n == "Atype" {
		return "string", "", false, ""
	}
	array := false
	if strings.HasSuffix(n, "s") && n != "Bytes" && n != "Strings" && n != "Ints" && n != "Uints" {
		// Uint64s, Ints, etc.
		if strings.HasSuffix(n, "64s") || strings.HasSuffix(n, "32s") || strings.HasSuffix(n, "16s") || strings.HasSuffix(n, "8s") ||
			n == "Ints" || n == "Uints" || n == "Strings" {
			array = true
			n = strings.TrimSuffix(n, "s")
		}
	}
	if n == "Strings" {
		return "array", "", true, "string"
	}
	if n == "Bytes" {
		return "string", "byte", false, ""
	}
	if n == "Bool" {
		return "boolean", "", array, "boolean"
	}
	if n == "String" || n == "Path" || n == "Enum" || n == "Fast" || n == "Wild" || n == "WildString" || n == "Valid" {
		if array {
			return "array", "", true, "string"
		}
		return "string", "", false, ""
	}
	if strings.HasPrefix(n, "Float") {
		if array {
			return "array", "", true, "number"
		}
		return "number", "double", false, ""
	}
	if strings.HasPrefix(n, "Int") || strings.HasPrefix(n, "Uint") || n == "Id" || n == "Enum8" || n == "Enum8i" || n == "Valid8" {
		format := "int64"
		if strings.Contains(n, "32") || strings.Contains(n, "16") || strings.Contains(n, "8") || n == "Int" || n == "Uint" {
			format = "int32"
		}
		if n == "Int64" || n == "Uint64" || n == "Id" {
			format = "int64"
		}
		if array {
			return "array", "", true, "integer"
		}
		return "integer", format, false, ""
	}
	if array {
		return "array", "", true, "string"
	}
	return "string", "", false, ""
}

func requiredFromArgs(args []ast.Expr) bool {
	for _, a := range args {
		if v, ok := boolLit(a); ok {
			return v
		}
	}
	return true
}

func stringPatterns(args []ast.Expr) (required bool, pattern string) {
	required = true
	for _, a := range args {
		if v, ok := boolLit(a); ok {
			required = v
			continue
		}
		if s, ok := stringLit(a); ok && pattern == "" {
			pattern = s
		}
	}
	return required, pattern
}

func boolLit(e ast.Expr) (bool, bool) {
	id, ok := e.(*ast.Ident)
	if !ok {
		return false, false
	}
	switch id.Name {
	case "true":
		return true, true
	case "false":
		return false, true
	default:
		return false, false
	}
}

func boolLitDefault(e ast.Expr, def bool) bool {
	if v, ok := boolLit(e); ok {
		return v
	}
	return def
}
