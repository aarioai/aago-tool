package scan

// Route is one HTTP endpoint discovered from router party registration.
type Route struct {
	Method        string
	Path          string // OpenAPI path: /users/{uid}
	RawPath       string // aago path: /users/{uid:uint64}
	Summary       string // route-line // comment, else full route (METHOD + path)
	Description   string // controller godoc line starting with "description:"; else empty
	OperationID   string // camelCase from full route (METHOD + path, no slashes)
	Tags          []string
	Auth          bool
	HandlerPkg    string
	HandlerRecv   string
	HandlerMethod string
	HandlerFile   string
	SourceFile    string
	SourceLine    int
	Params        []Param
}

// Param is a path / query / body field inferred from the route or controller.
type Param struct {
	Name        string
	In          string // path | query | body
	Type        string // string | integer | number | boolean | array
	Format      string
	Required    bool
	Pattern     string
	Description string
	ItemType    string // when Type == array
}
