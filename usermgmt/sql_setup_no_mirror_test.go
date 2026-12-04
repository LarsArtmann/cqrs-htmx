package usermgmt

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"regexp"
	"strings"
	"testing"
)

// TestSQLSetups_DoNotMirrorService pins the ADR-0038 rule that the SQL setup
// templates depend on interfaces only: no struct field, function parameter or
// result in the four setup files may refer to the concrete *Service type, so
// the ADR-0038 split of *Service into sub-services cannot break the setups.
func TestSQLSetups_DoNotMirrorService(t *testing.T) {
	files := []string{
		"sqlite_setup.go",
		"sql_setup_shared.go",
		"sql_hydrate.go",
		"stack_repositories.go",
	}

	for _, name := range files {
		t.Run(name, func(t *testing.T) {
			fset := token.NewFileSet()
			file, err := parser.ParseFile(fset, name, nil, parser.ParseComments)
			if err != nil {
				t.Fatalf("parse %s: %v", name, err)
			}

			findings := serviceMirrorFindings(fset, file)
			if len(findings) > 0 {
				t.Errorf(
					"%s must not mirror the *Service field layout (ADR-0038: interfaces only); found:\n%s",
					name, strings.Join(findings, "\n"),
				)
			}
		})
	}
}

// TestServiceMirrorFindings_PlantedShapes unit-tests serviceMirrorFindings on
// planted in-memory sources, so every detection branch is exercised without
// planting a *Service reference anywhere in the real tree.
func TestServiceMirrorFindings_PlantedShapes(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want []string
	}{
		{
			name: "usermgmt alias selector field",
			src: `package x

import u "example.com/usermgmt/v4"

type S struct {
	svc *u.Service
}
`,
			want: []string{"planted.go:6: *u.Service"},
		},
		{
			name: "default-name usermgmt import selector field",
			src: `package x

import "example.com/usermgmt/v4"

type S struct {
	svc *usermgmt.Service
}
`,
			want: []string{"planted.go:6: *usermgmt.Service"},
		},
		{
			name: "same-package pointer field and bare ident field",
			src: `package usermgmt

type S struct {
	other Service
	svc   *Service
}
`,
			want: []string{
				"planted.go:4: Service",
				"planted.go:5: *Service",
			},
		},
		{
			name: "local interface field and non-usermgmt selector are clean",
			src: `package x

import "database/sql"

type provider interface {
	Statuses() []int
}

type S struct {
	inner provider
	db    *sql.DB
}
`,
			want: nil,
		},
		{
			name: "non-usermgmt alias selector is clean",
			src: `package x

import w "example.com/other/v4"

type S struct {
	svc *w.Service
}
`,
			want: nil,
		},
		{
			name: "same-package func parameter",
			src: `package usermgmt

func approve(svc *Service) {}
`,
			want: []string{"planted.go:3: *Service"},
		},
		{
			name: "same-package func result",
			src: `package usermgmt

func current() *Service { return nil }
`,
			want: []string{"planted.go:3: *Service"},
		},
		{
			name: "empty valid file",
			src:  "package x\n",
			want: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := scanPlantedSource(t, tt.src)

			if len(got) != len(tt.want) {
				t.Fatalf("want %d finding(s) %q, got %d: %q", len(tt.want), tt.want, len(got), got)
			}

			for i := range tt.want {
				if got[i] != tt.want[i] {
					t.Errorf("finding %d: want %q, got %q", i, tt.want[i], got[i])
				}
			}
		})
	}
}

// scanPlantedSource parses src in memory as planted.go and returns the
// service-mirror findings, keeping the planted shapes out of the real tree.
func scanPlantedSource(t *testing.T, src string) []string {
	t.Helper()

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "planted.go", src, parser.ParseComments)
	if err != nil {
		t.Fatalf("parse planted source: %v", err)
	}

	return serviceMirrorFindings(fset, file)
}

// serviceMirrorFindings reports every type expression in file that refers to
// the identifier Service — written Service, *Service, or <alias>.Service with
// an alias that imports the usermgmt package — inside a struct field or a
// function parameter/result list. Each finding is "file:line: <type text>".
func serviceMirrorFindings(fset *token.FileSet, file *ast.File) []string {
	aliases := usermgmtImportAliases(file)

	var findings []string
	add := func(expr ast.Expr) {
		text, ok := serviceTypeText(expr, aliases)
		if !ok {
			return
		}
		pos := fset.Position(expr.Pos())
		findings = append(findings, fmt.Sprintf("%s:%d: %s", pos.Filename, pos.Line, text))
	}

	ast.Inspect(file, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.StructType:
			for _, field := range n.Fields.List {
				add(field.Type)
			}
		case *ast.FuncType:
			if n.Params != nil {
				for _, field := range n.Params.List {
					add(field.Type)
				}
			}
			if n.Results != nil {
				for _, field := range n.Results.List {
					add(field.Type)
				}
			}
		}

		return true
	})

	return findings
}

// usermgmtImportAliases collects the local names under which file imports the
// usermgmt package (an explicit alias, or the default package name for an
// unaliased import whose path resolves to the usermgmt package, optionally
// carrying a /vN major-version suffix).
func usermgmtImportAliases(file *ast.File) map[string]bool {
	aliases := make(map[string]bool)
	usermgmtPath := regexp.MustCompile(`(?:^|/)usermgmt(?:/v[0-9]+)?$`)

	for _, imp := range file.Imports {
		importPath := strings.Trim(imp.Path.Value, `"`)
		if !usermgmtPath.MatchString(importPath) {
			continue
		}
		name := "usermgmt"
		if imp.Name != nil {
			name = imp.Name.Name
		}
		aliases[name] = true
	}

	return aliases
}

// serviceTypeText renders expr as text when it refers to Service (a bare or
// dotted Service ident, possibly under a pointer); ok reports the match.
func serviceTypeText(expr ast.Expr, aliases map[string]bool) (string, bool) {
	switch node := expr.(type) {
	case *ast.StarExpr:
		inner, ok := serviceTypeText(node.X, aliases)
		if !ok {
			return "", false
		}
		return "*" + inner, true
	case *ast.SelectorExpr:
		ident, ok := node.X.(*ast.Ident)
		if ok && aliases[ident.Name] && node.Sel.Name == "Service" {
			return types.ExprString(expr), true
		}
	case *ast.Ident:
		if node.Name == "Service" {
			return types.ExprString(expr), true
		}
	}

	return "", false
}
