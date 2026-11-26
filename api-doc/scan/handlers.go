package scan

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"
)

type handlerDecl struct {
	PkgPath  string
	Recv     string
	Method   string
	File     string
	Func     *ast.FuncDecl
	FileAST  *ast.File
	FileSet  *token.FileSet
}

type controllerIndex struct {
	byPkgMethod map[string]*handlerDecl // pkgPath+"."+method
	byMethod    map[string][]*handlerDecl
}

func indexControllers(projectRoot string) (*controllerIndex, error) {
	idx := &controllerIndex{
		byPkgMethod: map[string]*handlerDecl{},
		byMethod:    map[string][]*handlerDecl{},
	}
	files, err := walkGoFiles(projectRoot)
	if err != nil {
		return nil, err
	}
	mod, _ := ModulePath(projectRoot)
	fset := token.NewFileSet()

	for _, file := range files {
		if !isControllerFile(file) {
			continue
		}
		af, err := parser.ParseFile(fset, file, nil, parser.ParseComments)
		if err != nil {
			continue
		}
		pkgPath := guessPkgPath(projectRoot, mod, file, af.Name.Name)
		for _, decl := range af.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if !ok || fd.Recv == nil || fd.Name == nil || fd.Body == nil {
				continue
			}
			if !isHTTPSVRHandler(fd) {
				continue
			}
			recv := recvTypeName(fd)
			h := &handlerDecl{
				PkgPath: pkgPath,
				Recv:    recv,
				Method:  fd.Name.Name,
				File:    file,
				Func:    fd,
				FileAST: af,
				FileSet: fset,
			}
			key := pkgPath + "." + fd.Name.Name
			idx.byPkgMethod[key] = h
			idx.byMethod[fd.Name.Name] = append(idx.byMethod[fd.Name.Name], h)
		}
	}
	return idx, nil
}

func isControllerFile(path string) bool {
	p := filepath.ToSlash(path)
	return strings.Contains(p, "/controller/") || strings.HasSuffix(filepath.Dir(p), "/controller")
}

func guessPkgPath(projectRoot, mod, file, pkgName string) string {
	dir := filepath.Dir(file)
	rel, err := filepath.Rel(projectRoot, dir)
	if err != nil {
		return pkgName
	}
	rel = filepath.ToSlash(rel)
	if mod == "" {
		return rel
	}
	if rel == "." {
		return mod
	}
	return mod + "/" + rel
}

func isHTTPSVRHandler(fd *ast.FuncDecl) bool {
	if fd.Type == nil || fd.Type.Params == nil || len(fd.Type.Params.List) != 1 {
		return false
	}
	field := fd.Type.Params.List[0]
	return typeContains(field.Type, "Context")
}

func typeContains(expr ast.Expr, name string) bool {
	switch t := expr.(type) {
	case *ast.Ident:
		return t.Name == name
	case *ast.StarExpr:
		return typeContains(t.X, name)
	case *ast.SelectorExpr:
		return t.Sel.Name == name
	default:
		return false
	}
}

func recvTypeName(fd *ast.FuncDecl) string {
	if fd.Recv == nil || len(fd.Recv.List) == 0 {
		return ""
	}
	return exprTypeName(fd.Recv.List[0].Type)
}

func exprTypeName(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.StarExpr:
		return exprTypeName(t.X)
	case *ast.SelectorExpr:
		return t.Sel.Name
	default:
		return ""
	}
}

func (idx *controllerIndex) enrich(r *Route, projectRoot string) {
	var h *handlerDecl
	if r.HandlerPkg != "" {
		h = idx.byPkgMethod[r.HandlerPkg+"."+r.HandlerMethod]
	}
	if h == nil {
		cands := idx.byMethod[r.HandlerMethod]
		if len(cands) == 1 {
			h = cands[0]
		} else if len(cands) > 1 && r.HandlerPkg != "" {
			for _, c := range cands {
				if c.PkgPath == r.HandlerPkg {
					h = c
					break
				}
			}
		}
	}
	if h == nil {
		return
	}
	r.HandlerPkg = h.PkgPath
	r.HandlerRecv = h.Recv
	r.HandlerFile = relSource(projectRoot, h.File)
	r.Description = descriptionFromDoc(h.Func)

	pathNames := pathParamNames(r.RawPath)
	extracted := extractParams(h.Func.Body, pathNames)
	r.Params = mergeParams(r.Params, extracted)
	if len(r.Tags) == 0 || (len(r.Tags) == 1 && r.Tags[0] == "default") {
		r.Tags = tagsFromPath(r.RawPath, h.PkgPath)
	}
}

// descriptionFromDoc returns text after a controller godoc line starting with "description:".
// If no such line exists, returns empty (caller must omit OpenAPI description).
func descriptionFromDoc(fd *ast.FuncDecl) string {
	if fd == nil || fd.Doc == nil {
		return ""
	}
	const prefix = "description:"
	for _, c := range fd.Doc.List {
		line := strings.TrimSpace(strings.TrimPrefix(c.Text, "//"))
		lower := strings.ToLower(line)
		if !strings.HasPrefix(lower, prefix) {
			continue
		}
		// preserve original casing of the value; strip prefix by length
		return strings.TrimSpace(line[len(prefix):])
	}
	return ""
}

func mergeParams(base, extra []Param) []Param {
	seen := map[string]int{}
	out := make([]Param, 0, len(base)+len(extra))
	for _, p := range base {
		key := p.In + ":" + p.Name
		seen[key] = len(out)
		out = append(out, p)
	}
	for _, p := range extra {
		key := p.In + ":" + p.Name
		if i, ok := seen[key]; ok {
			// prefer controller-inferred type/required/pattern
			if out[i].Type == "" {
				out[i].Type = p.Type
			}
			if out[i].Format == "" {
				out[i].Format = p.Format
			}
			if out[i].Pattern == "" {
				out[i].Pattern = p.Pattern
			}
			if p.Description != "" {
				out[i].Description = p.Description
			}
			continue
		}
		seen[key] = len(out)
		out = append(out, p)
	}
	return out
}
