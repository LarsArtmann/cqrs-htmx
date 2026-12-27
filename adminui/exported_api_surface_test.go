package adminui

import (
	"flag"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// update regenerates the committed golden artifact
// testdata/exported_api_surface.golden:
// go test . -run TestExportedAPISurface -update
var updateGolden = flag.Bool("update", false, "regenerate golden artifacts") //nolint:gochecknoglobals

// TestExportedAPISurface pins the package-level exported API surface of the
// adminui package: one line per exported type, const, var, function, and
// method (receiver first, parameter names dropped, as reflect prints it),
// sorted, compared byte-for-byte against the golden file. Adding or changing
// the exported API is deliberate: review the diff, then regenerate with
// -update. The scan includes the generated *_templ.go files, so templ
// components that export a top-level declaration (currently Layout) are
// pinned too.
func TestExportedAPISurface(t *testing.T) {
	const golden = "testdata/exported_api_surface.golden"

	got := exportedAPISurface(t, ".")

	if *updateGolden {
		if err := os.MkdirAll("testdata", 0o750); err != nil {
			t.Fatalf("create testdata directory: %v", err)
		}
		if err := os.WriteFile(golden, []byte(got), 0o600); err != nil {
			t.Fatalf("rewrite %s: %v", golden, err)
		}
	}

	pinned, err := os.ReadFile(golden)
	if err != nil {
		t.Fatalf("read %s: %v", golden, err)
	}

	if string(pinned) != got {
		t.Errorf(
			"adminui exported API surface drifted from %s; review the diff, then regenerate with -update\n--- pinned\n%s--- got\n%s",
			golden,
			pinned,
			got,
		)
	}
}

// exportedAPISurface renders every package-level exported declaration of the
// Go files in dir (test files excluded) as one sorted line each, mirroring
// the reflect-based format of usermgmt's TestService_ExportedAPISurface.
func exportedAPISurface(t *testing.T, dir string) string {
	t.Helper()

	parsed := parsePackageFiles(t, goSourceFiles(t, dir))

	lines := make([]string, 0, 64)
	for _, file := range parsed {
		for _, decl := range file.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if !ast.IsExported(d.Name.Name) {
					continue
				}
				lines = append(lines, funcDeclLine(d))
			case *ast.GenDecl:
				lines = append(lines, genDeclLines(d)...)
			}
		}
	}
	slices.Sort(lines)
	return strings.Join(lines, "\n") + "\n"
}

// goSourceFiles returns the sorted non-test Go files of dir.
func goSourceFiles(t *testing.T, dir string) []string {
	t.Helper()

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read %s: %v", dir, err)
	}
	files := make([]string, 0, len(entries))
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		files = append(files, filepath.Join(dir, name))
	}
	slices.Sort(files)
	return files
}

// parsePackageFiles parses files in order, failing the test on the first
// syntax error.
func parsePackageFiles(t *testing.T, files []string) []*ast.File {
	t.Helper()

	fset := token.NewFileSet()
	parsed := make([]*ast.File, 0, len(files))
	for _, file := range files {
		f, err := parser.ParseFile(fset, file, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatalf("parse %s: %v", file, err)
		}
		parsed = append(parsed, f)
	}
	return parsed
}

// funcDeclLine renders an exported function or method as
// "Name(receiver, params) results", the way reflect prints a method type.
func funcDeclLine(d *ast.FuncDecl) string {
	var recv ast.Expr
	if d.Recv != nil && len(d.Recv.List) > 0 {
		recv = d.Recv.List[0].Type
	}
	return signature(d.Name.Name, d.Type, recv)
}

// genDeclLines renders the exported type, const, and var specs of one
// declaration block.
func genDeclLines(d *ast.GenDecl) []string {
	kind := "const"
	if d.Tok == token.VAR {
		kind = "var"
	}
	lines := make([]string, 0, len(d.Specs))
	for _, spec := range d.Specs {
		switch s := spec.(type) {
		case *ast.TypeSpec:
			if ast.IsExported(s.Name.Name) {
				lines = append(lines, typeSpecLine(s))
			}
		case *ast.ValueSpec:
			lines = append(lines, valueSpecLines(kind, s)...)
		}
	}
	return lines
}

// typeSpecLine renders an exported type declaration as
// "type Name[TypeParams]".
func typeSpecLine(s *ast.TypeSpec) string {
	line := "type " + s.Name.Name
	if s.TypeParams != nil && len(s.TypeParams.List) > 0 {
		parts := make([]string, 0, len(s.TypeParams.List))
		for _, f := range s.TypeParams.List {
			parts = append(parts, types.ExprString(f.Type))
		}
		line += "[" + strings.Join(parts, ", ") + "]"
	}
	return line
}

// valueSpecLines renders the exported names of one const or var spec as
// "kind Name = value" (the value omitted for iota continuations).
func valueSpecLines(kind string, s *ast.ValueSpec) []string {
	lines := make([]string, 0, len(s.Names))
	for i, name := range s.Names {
		if !ast.IsExported(name.Name) {
			continue
		}
		val := ""
		if i < len(s.Values) {
			val = " = " + types.ExprString(s.Values[i])
		}
		lines = append(lines, kind+" "+name.Name+val)
	}
	return lines
}

// signature renders name plus a function type without its "func" keyword and
// without parameter names, prepending the receiver as reflect would.
func signature(name string, fn *ast.FuncType, recv ast.Expr) string {
	params := dropParamNames(fn.Params)
	if recv != nil {
		merged := make([]*ast.Field, 0, len(params.List)+1)
		merged = append(merged, &ast.Field{Type: recv})
		merged = append(merged, params.List...)
		params = &ast.FieldList{List: merged}
	}
	rendered := &ast.FuncType{Params: params, Results: dropParamNames(fn.Results)}
	return name + strings.TrimPrefix(types.ExprString(rendered), "func")
}

func dropParamNames(fl *ast.FieldList) *ast.FieldList {
	if fl == nil {
		return nil
	}
	out := &ast.FieldList{}
	for _, field := range fl.List {
		out.List = append(out.List, &ast.Field{Type: field.Type})
	}
	return out
}
