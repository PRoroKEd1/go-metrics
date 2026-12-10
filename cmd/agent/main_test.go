package main

import (
	"io"
	"os"
	"strings"
	"testing"
)

func TestParseConfig_EnvPriority(t *testing.T) {
	os.Setenv("ADDRESS", "127.0.0.1:9090")
	defer os.Unsetenv("ADDRESS")

	args := []string{"-a", "localhost:8080"}
	cfg, err := parseConfig(args)

	if err != nil {
		t.Fatalf("ожидалось отсутствие ошибки, получили: %v", err)
	}
	if cfg.Addr != "127.0.0.1:9090" {
		t.Errorf("ожидался адрес 127.0.0.1:9090, получили: %s", cfg.Addr)
	}
}

func TestPrintBuildInfo(t *testing.T) {
	oldStdout := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("не удалось создать pipe: %v", err)
	}
	os.Stdout = w

	printBuildInfo()

	w.Close()
	os.Stdout = oldStdout

	outBytes, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("не удалось прочитать stdout: %v", err)
	}
	out := string(outBytes)

	expected := "Build version: N/A\nBuild date: N/A\nBuild commit: N/A\n"
	if !strings.Contains(out, expected) {
		t.Errorf("ожидался вывод %q, получено %q", expected, out)
	}
}
