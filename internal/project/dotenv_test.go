package project

import (
	"os"
	"path/filepath"
	"testing"
)

func writeTmp(t *testing.T, content string) string {
	t.Helper()
	f, err := os.CreateTemp(t.TempDir(), "*.env")
	if err != nil {
		t.Fatal(err)
	}
	f.WriteString(content)
	f.Close()
	return f.Name()
}

func TestParseDotEnv_basic(t *testing.T) {
	path := writeTmp(t, "KEY=value\nOTHER=123\n")
	env, err := ParseDotEnv(path)
	if err != nil {
		t.Fatal(err)
	}
	if env["KEY"] != "value" || env["OTHER"] != "123" {
		t.Fatalf("unexpected: %v", env)
	}
}

func TestParseDotEnv_quotes(t *testing.T) {
	path := writeTmp(t, `
DOUBLE="hello world"
SINGLE='hello world'
ESCAPE="say \"hi\""
`)
	env, err := ParseDotEnv(path)
	if err != nil {
		t.Fatal(err)
	}
	if env["DOUBLE"] != "hello world" {
		t.Errorf("DOUBLE: got %q", env["DOUBLE"])
	}
	if env["SINGLE"] != "hello world" {
		t.Errorf("SINGLE: got %q", env["SINGLE"])
	}
	if env["ESCAPE"] != `say "hi"` {
		t.Errorf("ESCAPE: got %q", env["ESCAPE"])
	}
}

func TestParseDotEnv_comments(t *testing.T) {
	path := writeTmp(t, `
# full-line comment
KEY=value # inline comment
`)
	env, err := ParseDotEnv(path)
	if err != nil {
		t.Fatal(err)
	}
	if env["KEY"] != "value" {
		t.Errorf("KEY: got %q", env["KEY"])
	}
	if _, ok := env["# full-line comment"]; ok {
		t.Error("comment line should not appear as a key")
	}
}

func TestParseDotEnv_exportPrefix(t *testing.T) {
	path := writeTmp(t, "export FOO=bar\n")
	env, err := ParseDotEnv(path)
	if err != nil {
		t.Fatal(err)
	}
	if env["FOO"] != "bar" {
		t.Errorf("FOO: got %q", env["FOO"])
	}
}

func TestParseDotEnv_notFound(t *testing.T) {
	_, err := ParseDotEnv(filepath.Join(t.TempDir(), "missing.env"))
	if err == nil {
		t.Error("expected error for missing file")
	}
}

func TestParseDotEnv_blankAndComments(t *testing.T) {
	path := writeTmp(t, "\n\n# comment\n\nKEY=value\n")
	env, err := ParseDotEnv(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(env) != 1 || env["KEY"] != "value" {
		t.Fatalf("unexpected: %v", env)
	}
}
