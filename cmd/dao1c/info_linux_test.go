package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dmitrykvasnikov/dao1c/internal/platform"
)

func TestInfoMixedFiles(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "1cv8"), []byte("not ELF"), 0755); err != nil {
		t.Fatal(err)
	}
	// The running Go test binary is a local ELF fixture.
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(exe, filepath.Join(dir, "1cv8c")); err != nil {
		t.Fatal(err)
	}
	cs := []platform.Candidate{{Dir: dir, Executables: []string{"1cv8", "1cv8c"}}}
	var out strings.Builder
	if err := showInfo(&out, cs, "1"); err == nil {
		t.Fatal("expected partial failure")
	}
	for _, part := range []string{"1cv8: не удалось прочитать ELF", "1cv8c: ELFCLASS", ", EM_"} {
		if !strings.Contains(out.String(), part) {
			t.Fatal(out.String())
		}
	}
}
