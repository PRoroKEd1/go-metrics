package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"

	"golang.org/x/tools/go/analysis"
)

func TestExitCheckAnalyzer(t *testing.T) {
	src := `package main
import "os"
func main() {
	os.Exit(1)
}`
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "main.go", src, parser.ParseComments)
	if err != nil {
		t.Fatalf("ошибка парсинга кода: %v", err)
	}

	var reported bool
	pass := &analysis.Pass{
		Fset:  fset,
		Files: []*ast.File{file},
		Pkg:   types.NewPackage("main", "main"),
		Report: func(d analysis.Diagnostic) {
			reported = true
		},
	}

	_, err = runExitCheck(pass)
	if err != nil {
		t.Fatalf("ошибка выполнения анализатора: %v", err)
	}
	if !reported {
		t.Errorf("ожидалось предупреждение о вызове os.Exit в функции main")
	}
}
