package main

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenerateReset(t *testing.T) {
	tmpDir := t.TempDir()
	src := `package sample

import "time"

type Count int
type Tags []string
type Dict map[string]int

type ChildStruct struct {
	V int
}

// generate:reset
type ResetableStruct struct {
	i        int
	c        Count
	cP       *Count
	str      string
	flag     bool
	strP     *string
	s        []int
	tags     Tags
	sP       *[]int
	m        map[string]string
	dict     Dict
	mP       *map[string]string
	child    *ResetableStruct
	childVal ChildStruct
	ext      time.Time
	extP     *time.Time
}
`
	samplePath := filepath.Join(tmpDir, "sample.go")
	if err := os.WriteFile(samplePath, []byte(src), 0644); err != nil {
		t.Fatalf("не удалось создать тестовый файл: %v", err)
	}

	if err := Generate(tmpDir); err != nil {
		t.Fatalf("ошибка генерации: %v", err)
	}

	genPath := filepath.Join(tmpDir, "reset.gen.go")
	genBytes, err := os.ReadFile(genPath)
	if err != nil {
		t.Fatalf("файл reset.gen.go не был создан: %v", err)
	}

	genCode := string(genBytes)
	expectedParts := []string{
		"func (rs *ResetableStruct) Reset()",
		"rs.i = 0",
		"rs.c = 0",
		"*rs.cP = 0",
		"rs.tags = rs.tags[:0]",
		"clear(rs.dict)",
	}

	for _, part := range expectedParts {
		if !strings.Contains(genCode, part) {
			t.Errorf("сгенерированный код не содержит ожидаемый фрагмент %q:\n%s", part, genCode)
		}
	}

	fset := token.NewFileSet()
	f1, err := parser.ParseFile(fset, samplePath, nil, 0)
	if err != nil {
		t.Fatalf("ошибка парсинга sample.go: %v", err)
	}
	f2, err := parser.ParseFile(fset, genPath, nil, 0)
	if err != nil {
		t.Fatalf("ошибка парсинга reset.gen.go: %v", err)
	}

	conf := types.Config{Importer: importer.Default()}
	if _, err := conf.Check("sample", fset, []*ast.File{f1, f2}, nil); err != nil {
		t.Fatalf("сгенерированный пакет не компилируется: %v\nКод:\n%s", err, genCode)
	}
}
