package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBase(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	dir := filepath.Join(home, ".1C", "1cestart")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "ibases.v8i")
	var out strings.Builder
	if err := runBase(&out, []string{"list"}); !os.IsNotExist(err) {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := runBase(&out, []string{"list"}); err != nil || !strings.Contains(out.String(), "нет зарегистрированных") {
		t.Fatalf("%s: %v", out.String(), err)
	}
	data := "[Первая]\nConnect=File=\"/example/a\";\n[Вторая]\nConnect=Srvr=srv.example;Ref=demo;Other=ignored;\n"
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		args, want string
		fail       bool
	}{
		{"info 1", "Файловая", false},
		{"list", "Серверная", false},
		{"info 2", "Имя в кластере: demo", false},
		{"info 3", "нет базы №3", true},
		{"info 0", "положительный", true},
	} {
		out.Reset()
		err := runBase(&out, strings.Fields(tc.args))
		if (err != nil) != tc.fail {
			t.Fatalf("%s: %v", tc.args, err)
		}
		if err != nil {
			out.WriteString(err.Error())
		}
		if !strings.Contains(out.String(), tc.want) || strings.Contains(out.String(), "ignored") || tc.args == "list" && strings.Contains(out.String(), "srv.example") {
			t.Fatal(out.String())
		}
	}
}
