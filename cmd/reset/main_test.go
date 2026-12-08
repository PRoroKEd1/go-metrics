package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenerateReset(t *testing.T) {
	tmpDir := t.TempDir()
	src := `package sample

import "time"

// generate:reset
type ResetableStruct struct {
	i        int
	str      string
	flag     bool
	strP     *string
	s        []int
	sP       *[]int
	m        map[string]string
	mP       *map[string]string
	child    *ResetableStruct
	childVal ResetableStruct
	ext      time.Time
	extP     *time.Time
}
`
	if err := os.WriteFile(filepath.Join(tmpDir, "sample.go"), []byte(src), 0644); err != nil {
		t.Fatalf("не удалось создать тестовый файл: %v", err)
	}

	if err := Generate(tmpDir); err != nil {
		t.Fatalf("ошибка генерации: %v", err)
	}

	genBytes, err := os.ReadFile(filepath.Join(tmpDir, "reset.gen.go"))
	if err != nil {
		t.Fatalf("файл reset.gen.go не был создан: %v", err)
	}

	genCode := string(genBytes)
	expectedParts := []string{
		"func (rs *ResetableStruct) Reset()",
		"rs.i = 0",
		`rs.str = ""`,
		"rs.flag = false",
		"*rs.strP = \"\"",
		"rs.s = rs.s[:0]",
		"clear(rs.m)",
		"resetter.Reset()",
	}

	for _, part := range expectedParts {
		if !strings.Contains(genCode, part) {
			t.Errorf("сгенерированный код не содержит ожидаемый фрагмент %q:\n%s", part, genCode)
		}
	}
}
