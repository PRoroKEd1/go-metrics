package main

import (
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestExitCheckAnalyzer(t *testing.T) {
	tmpDir := t.TempDir()

	aliasDir := filepath.Join(tmpDir, "src", "aliasmain")
	if err := os.MkdirAll(aliasDir, 0755); err != nil {
		t.Fatalf("не удалось создать директорию: %v", err)
	}
	aliasCode := `package main

import myos "os"

func helper() {
	myos.Exit(1) // вызов вне main разрешен
}

func main() {
	myos.Exit(1) // want "прямой вызов os.Exit в функции main пакета main запрещен"
}
`
	if err := os.WriteFile(filepath.Join(aliasDir, "main.go"), []byte(aliasCode), 0644); err != nil {
		t.Fatalf("не удалось записать файл: %v", err)
	}

	localObjDir := filepath.Join(tmpDir, "src", "localobj")
	if err := os.MkdirAll(localObjDir, 0755); err != nil {
		t.Fatalf("не удалось создать директорию: %v", err)
	}
	localObjCode := `package main

type runner struct{}

func (runner) Exit(code int) {}

func main() {
	var os runner
	os.Exit(0)
}
`
	if err := os.WriteFile(filepath.Join(localObjDir, "main.go"), []byte(localObjCode), 0644); err != nil {
		t.Fatalf("не удалось записать файл: %v", err)
	}

	analysistest.Run(t, tmpDir, ExitCheckAnalyzer, "aliasmain", "localobj")
}
