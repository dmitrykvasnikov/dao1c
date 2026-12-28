package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFindSnapshotScopeCLI(t *testing.T) {
	const module = "CommonModules/ДвиженияТоваров/Ext/Module.bsl"
	const object = "Documents/РасходТоваров/Ext/ObjectModule.bsl"
	const shared = "Общая проба"
	const first, second, updated = "Кедр71", "Сосна82", "Ясень93"
	root := t.TempDir()
	a, b := filepath.Join(root, "A"), filepath.Join(root, "B")
	for _, dir := range []string{a, b} {
		if err := os.CopyFS(dir, os.DirFS("../../examples/e09")); err != nil {
			t.Fatal(err)
		}
	}
	mark := func(dir, word string) {
		t.Helper()
		text := "// " + word + "\n// " + shared + "\n// Контекст " + word + "\n"
		if err := os.WriteFile(filepath.Join(dir, module), []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	check := func(want string, args ...string) {
		t.Helper()
		var out, stderr strings.Builder
		code := runCLI(append([]string{"dump"}, args...), &out, &stderr)
		if code != 0 || stderr.Len() != 0 || out.String() != want {
			t.Fatalf("%v: code %d, stderr %q, got %q, want %q", args, code, stderr.String(), out.String(), want)
		}
	}
	snapshot := func(dir, word string, absent ...string) {
		t.Helper()
		check(module+":1: // "+word+"\n"+module+":3: // Контекст "+word+"\n", "find", dir, word)
		for _, other := range absent {
			check("Совпадений нет.\n", "find", dir, other)
		}
		// The shared hit is identical, but its context depends on the selected root.
		check(module+":2: // "+shared+"\n", "find", dir, shared)
		check("1: // "+word+"\n2: // "+shared+"\n3: // Контекст "+word+"\n", "source", dir, module, "1", "3")
	}
	mark(a, first)
	mark(b, second)
	snapshot(a, first, second)
	snapshot(b, second, first)
	snapshot(a, first, second)
	mark(a, updated)
	snapshot(a, updated, first, second)

	// A later invalid file must suppress the earlier hits in A only.
	if err := os.WriteFile(filepath.Join(a, object), []byte{0xff}, 0600); err != nil {
		t.Fatal(err)
	}
	var out, stderr strings.Builder
	code := runCLI([]string{"dump", "find", a, updated}, &out, &stderr)
	if code != 1 || out.Len() != 0 || !strings.Contains(stderr.String(), object) || !strings.Contains(stderr.String(), "UTF-8") {
		t.Fatalf("code %d, stdout %q, stderr %q", code, out.String(), stderr.String())
	}
	snapshot(b, second, first, updated)
}
