package main

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dmitrykvasnikov/dao1c/internal/platform"
)

func TestPrintList(t *testing.T) {
	var out strings.Builder
	if err := printList(&out, nil); err != nil {
		t.Fatal(err)
	}
	if out.String() != "Версионные каталоги не найдены.\n" {
		t.Fatal(out.String())
	}
	out.Reset()
	candidates := []platform.Candidate{{Dir: "/opt/1cv8/x86_64/8.5.1.1", PathArch: "x86_64", PathVersion: "8.5.1.1"}}
	if err := printList(&out, candidates); err != nil {
		t.Fatal(err)
	}
	got := strings.Join(strings.Fields(out.String()), " ")
	want := "№ Версия (путь) Архитектура (путь) Каталог Исполняемые файлы 1 8.5.1.1 x86_64 /opt/1cv8/x86_64/8.5.1.1 —"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestInfoSelectors(t *testing.T) {
	dir := t.TempDir()
	cs := []platform.Candidate{{Dir: t.TempDir()}, {Dir: dir, PathVersion: "8.3.27.1508", PathArch: "x86_64"}}
	var list strings.Builder
	if err := printList(&list, cs); err != nil {
		t.Fatal(err)
	}
	if strings.Fields(strings.Split(list.String(), "\n")[2])[0] != "2" {
		t.Fatal(list.String())
	}
	for _, key := range []string{"2", dir, dir + string(filepath.Separator)} {
		var out strings.Builder
		if err := showInfo(&out, cs, key); err != nil {
			t.Fatal(err)
		}
		for _, part := range []string{"Платформа №2", dir, "8.3.27.1508", "не найдены"} {
			if !strings.Contains(out.String(), part) {
				t.Fatal(out.String())
			}
		}
	}
	for _, key := range []string{"0", "-1", "foo", ""} {
		if _, err := selectPlatform(cs, key); !errors.Is(err, errSelector) {
			t.Errorf("%q: %v", key, err)
		}
	}
	for _, key := range []string{"3", t.TempDir()} {
		if _, err := selectPlatform(cs, key); err == nil || errors.Is(err, errSelector) {
			t.Errorf("%q: %v", key, err)
		}
	}
	if _, err := selectPlatform(nil, "1"); err == nil || !strings.Contains(err.Error(), "№1") {
		t.Fatal(err)
	}
}
