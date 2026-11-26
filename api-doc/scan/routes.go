package scan

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strconv"
	"strings"
)

var httpMethods = map[string]string{
	"Get":     "GET",
	"Post":    "POST",
	"Put":     "PUT",
	"Patch":   "PATCH",
	"Delete":  "DELETE",
	"Head":    "HEAD",
	"Options": "OPTIONS",
	"Connect": "CONNECT",
	"Trace":   "TRACE",
	"Any":     "ANY",
}

type partyState struct {
	prefix string
	auth   bool
}

// Project scans router sources and enriches routes from controller bodies.
func Project(projectRoot, routerDir string) ([]Route, error) {
	files, err := walkGoFiles(routerDir)
	if err != nil {
		return nil, err
	}
	fset := token.NewFileSet()
	var routes []Route
	handlerIndex, err := indexControllers(projectRoot)
	if err != nil {
		return nil, err
	}

	for _, file := range files {
		// skip middleware-only trees if desired — still OK to parse
		rs, err := scanRouterFile(fset, projectRoot, file, handlerIndex)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
		routes = append(routes, rs...)
	}
	return routes, nil
}

func scanRouterFile(fset *token.FileSet, projectRoot, file string, handlers *controllerIndex) ([]Route, error) {
	src, err := parser.ParseFile(fset, file, nil, parser.ParseComments)
	if err != nil {
		return nil, err
	}

	imports := importMap(src)
	parties := map[string]partyState{
		"parent": {prefix: "", auth: false},
		"rt":     {prefix: "", auth: false},
		"router": {prefix: "", auth: false},
	}
	recvPkg := map[string]string{} // local var → import path of controller package

	var routes []Route

	ast.Inspect(src, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.AssignStmt:
			for i, lhs := range x.Lhs {
				ident, ok := lhs.(*ast.Ident)
				if !ok || i >= len(x.Rhs) {
					continue
				}
				if call, ok := x.Rhs[i].(*ast.CallExpr); ok {
					if prefix, auth, ok := parsePartyCall(call, parties); ok {
						parties[ident.Name] = partyState{prefix: prefix, auth: auth}
						continue
					}
					if pkgPath, ok := parseControllerNew(call, imports); ok {
						recvPkg[ident.Name] = pkgPath
					}
				}
			}
		case *ast.CallExpr:
			method, pathLit, handlersArgs, ok := parseRouteCall(x)
			if !ok {
				return true
			}
			recvName := receiverName(x.Fun)
			st := parties[recvName]
			rawPath := joinURL(st.prefix, pathLit)
			pos := fset.Position(x.Pos())
			comment := trailingComment(src, fset, x)

			for _, h := range handlersArgs {
				sel, ok := h.(*ast.SelectorExpr)
				if !ok {
					continue
				}
				pkgPath := ""
				if id, ok := sel.X.(*ast.Ident); ok {
					pkgPath = recvPkg[id.Name]
				}
				r := Route{
					Method:        method,
					Path:          openAPIPath(rawPath),
					RawPath:       rawPath,
					Summary:       comment, // route-line // comment only; FinalizeMeta fills fallback
					Auth:          st.auth || looksLikeAuthParty(st.prefix),
					HandlerPkg:    pkgPath,
					HandlerMethod: sel.Sel.Name,
					SourceFile:    file,
					SourceLine:    pos.Line,
					Params:        pathParamsFromPattern(rawPath),
					Tags:          tagsFromPath(rawPath, pkgPath),
				}
				if handlers != nil {
					handlers.enrich(&r, projectRoot)
				}
				r.SourceFile = relSource(projectRoot, r.SourceFile)
				FinalizeMeta(&r)
				routes = append(routes, r)
			}
		}
		return true
	})
	return routes, nil
}

func parsePartyCall(call *ast.CallExpr, parties map[string]partyState) (prefix string, auth bool, ok bool) {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Party" || len(call.Args) < 1 {
		return "", false, false
	}
	pathLit, ok := stringLit(call.Args[0])
	if !ok {
		return "", false, false
	}
	parentName := ""
	if id, ok := sel.X.(*ast.Ident); ok {
		parentName = id.Name
	}
	parent := parties[parentName]
	prefix = joinURL(parent.prefix, pathLit)
	auth = parent.auth
	for _, arg := range call.Args[1:] {
		if sel, ok := arg.(*ast.SelectorExpr); ok {
			name := strings.ToLower(sel.Sel.Name)
			if strings.Contains(name, "auth") {
				auth = true
			}
		}
		if id, ok := arg.(*ast.Ident); ok {
			if strings.Contains(strings.ToLower(id.Name), "auth") {
				auth = true
			}
		}
	}
	return prefix, auth, true
}

func parseRouteCall(call *ast.CallExpr) (method, path string, handlers []ast.Expr, ok bool) {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return "", "", nil, false
	}
	method, ok = httpMethods[sel.Sel.Name]
	if !ok || len(call.Args) < 2 {
		return "", "", nil, false
	}
	// Handle(method, path, handlers...) — skip for simplicity unless string method
	if sel.Sel.Name == "Handle" {
		return "", "", nil, false
	}
	path, ok = stringLit(call.Args[0])
	if !ok {
		return "", "", nil, false
	}
	return method, path, call.Args[1:], true
}

func parseControllerNew(call *ast.CallExpr, imports map[string]string) (pkgPath string, ok bool) {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "New" {
		return "", false
	}
	pkgIdent, ok := sel.X.(*ast.Ident)
	if !ok {
		return "", false
	}
	pkgPath, ok = imports[pkgIdent.Name]
	if !ok {
		return "", false
	}
	// prefer controller packages
	if !strings.Contains(pkgPath, "/controller") && !strings.HasSuffix(pkgPath, "controller") {
		// still accept — New() on middleware etc. filtered by later enrich
		return pkgPath, true
	}
	return pkgPath, true
}

func importMap(f *ast.File) map[string]string {
	out := map[string]string{}
	for _, imp := range f.Imports {
		path, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			continue
		}
		name := ""
		if imp.Name != nil {
			name = imp.Name.Name
		} else {
			// last path segment
			parts := strings.Split(path, "/")
			name = parts[len(parts)-1]
		}
		out[name] = path
	}
	return out
}

func stringLit(e ast.Expr) (string, bool) {
	bl, ok := e.(*ast.BasicLit)
	if !ok || bl.Kind != token.STRING {
		return "", false
	}
	s, err := strconv.Unquote(bl.Value)
	if err != nil {
		return "", false
	}
	return s, true
}

func receiverName(fun ast.Expr) string {
	sel, ok := fun.(*ast.SelectorExpr)
	if !ok {
		return ""
	}
	if id, ok := sel.X.(*ast.Ident); ok {
		return id.Name
	}
	return ""
}

func trailingComment(f *ast.File, fset *token.FileSet, call *ast.CallExpr) string {
	end := fset.Position(call.End())
	for _, cg := range f.Comments {
		for _, c := range cg.List {
			pos := fset.Position(c.Pos())
			if pos.Line != end.Line {
				continue
			}
			if pos.Filename != end.Filename {
				continue
			}
			if pos.Column <= end.Column {
				continue
			}
			return strings.TrimSpace(strings.TrimPrefix(c.Text, "//"))
		}
	}
	return ""
}

func looksLikeAuthParty(prefix string) bool {
	p := strings.ToLower(prefix)
	return strings.Contains(p, "auth") || strings.Contains(p, "authed")
}

func tagsFromPath(rawPath, pkgPath string) []string {
	if pkgPath != "" {
		// .../module/bs/controller → bs
		parts := strings.Split(pkgPath, "/")
		for i, p := range parts {
			if p == "module" && i+1 < len(parts) {
				return []string{parts[i+1]}
			}
		}
		for i, p := range parts {
			if p == "controller" && i > 0 {
				return []string{parts[i-1]}
			}
		}
	}
	segs := strings.Split(strings.Trim(rawPath, "/"), "/")
	for _, s := range segs {
		if s == "" || strings.HasPrefix(s, "{") {
			continue
		}
		if s == "v1" || s == "v2" || s == "api" || s == "authed" {
			continue
		}
		return []string{s}
	}
	return []string{"default"}
}

// relative source path for docs
func relSource(projectRoot, file string) string {
	rel, err := filepath.Rel(projectRoot, file)
	if err != nil {
		return file
	}
	return filepath.ToSlash(rel)
}
