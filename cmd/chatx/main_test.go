package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func repositoryRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("could not locate repository root")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
}

func buildBinary(t *testing.T) string {
	t.Helper()
	root := repositoryRoot(t)
	name := "chatx-test"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	path := filepath.Join(t.TempDir(), name)
	cmd := exec.Command("go", "build", "-o", path, "./cmd/chatx")
	cmd.Dir = root
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build binary: %v\n%s", err, output)
	}
	return path
}

func TestBinaryEndToEnd(t *testing.T) {
	binary := buildBinary(t)
	root := repositoryRoot(t)
	fixture := filepath.Join(root, "testdata", "conversations.json")

	version := exec.Command(binary, "--version")
	output, err := version.CombinedOutput()
	if err != nil {
		t.Fatalf("--version failed: %v\n%s", err, output)
	}
	if strings.TrimSpace(string(output)) != "dev" {
		t.Fatalf("version output = %q", output)
	}

	ambiguous := exec.Command(binary, "export", "--input", fixture, "--query", "Garden")
	output, err = ambiguous.CombinedOutput()
	if err == nil {
		t.Fatal("ambiguous export unexpectedly succeeded")
	}
	if !strings.Contains(string(output), "refusing to guess") {
		t.Fatalf("unexpected ambiguity output: %s", output)
	}

	exportPath := filepath.Join(t.TempDir(), "meal.md")
	success := exec.Command(binary,
		"export",
		"--input", fixture,
		"--query", "Weekend Meal Prep",
		"--exact",
		"--output", exportPath,
	)
	output, err = success.CombinedOutput()
	if err != nil {
		t.Fatalf("export failed: %v\n%s", err, output)
	}
	data, err := os.ReadFile(exportPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "# Weekend Meal Prep") {
		t.Fatalf("unexpected export content: %s", data)
	}
}
