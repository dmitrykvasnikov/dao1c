package main

import (
	"errors"
	"github.com/dmitrykvasnikov/dao1c/internal/infobase"
	"github.com/dmitrykvasnikov/dao1c/internal/launch"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestLaunchFlags(t *testing.T) {
	for _, s := range []string{"dump", "dump 1", "dump 1 --platform 1", "dump 1 --dry-run --dry-run", "dump 1 --dry-run /tmp", "check", "check 1 --dry-run --dry-run", "open", "open 2 --dry-run=false", "designer 1 --dry-run --platform 0", "open 1 --dry-run --platform", "open 2 --dry-run --dry-run", "open 1 --dry-run --platform 1 --platform 2"} {
		if err := runBase(io.Discard, strings.Fields(s)); !errors.Is(err, errLaunchUsage) {
			t.Errorf("%q: %v", s, err)
		}
	}
	for s, want := range map[string]int{"--dry-run": 0, "--dry-run --platform 2": 2, "--platform 1 --dry-run": 1} {
		if got, err := parseLaunch(strings.Fields(s)); err != nil || got.number != want || !got.dry {
			t.Errorf("%q: %v %v", s, got, err)
		}
	}
}

func TestExecuteFile(t *testing.T) {
	dir := t.TempDir()
	e := infobase.Entry{Name: "Учебная", File: dir}
	p := launch.Plan{Action: "open", Program: "1cv8", Args: []string{"ENTERPRISE", "/F" + dir, "/Lru", "/VLru_RU"}}
	calls := 0
	run := func(program string, args ...string) error {
		calls++
		if program != p.Program || !slices.Equal(args, p.Args) {
			t.Fatal("wrong arguments")
		}
		return nil
	}
	check := func(answer string, ok bool) {
		t.Helper()
		var out strings.Builder
		before := calls
		err := executePlan(strings.NewReader(answer), &out, e, p, "", run)
		if (err == nil) != ok || (calls > before) != ok || strings.Contains(out.String(), dir) {
			t.Fatalf("unexpected result %v", err)
		}
	}
	check("Учебная\n", false)
	if err := os.WriteFile(filepath.Join(dir, "1Cv8.1CD"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	check("", false)
	check("Другая\n", false)
	check("Учебная\n", true)
	p.Action = "dump"
	check("Учебная\n", false)
	p.Action = "open"
	p.Program = "1cv8t"
	check("Учебная\n", false)
	p.Program = "1cv8"
	e.File = ""
	e.Server = "example"
	e.Ref = "demo"
	check("Учебная\n", false)
}

func TestCheckExecution(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	t.Setenv("TMP", tmp)
	t.Setenv("TEMP", tmp)
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "1Cv8.1CD"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	const clean = "\ufeffОшибок не обнаружено\r\n"
	for _, e := range []infobase.Entry{{Name: "A", File: dir}, {Name: "B", Server: "srv.example", Ref: "demo"}} {
		for _, tc := range []struct {
			answer, log string
			fail, ok    bool
		}{
			{"", clean, false, false}, {e.Name, clean, false, true}, {e.Name, clean, true, false}, {e.Name, "", false, false}, {e.Name, "missing", false, false}, {e.Name, clean + "secret", false, false}, {e.Name, clean + strings.Repeat(" ", 4100) + "secret", false, false},
		} {
			p := launch.Plan{Program: "1cv8", Action: "check", Args: []string{"DESIGNER", "target", "/Lru", "/VLru_RU", "/CheckConfig", "-ThinClient", "-Server"}}
			called := false
			var out strings.Builder
			err := executePlan(strings.NewReader(tc.answer+"\n"), &out, e, p, "", func(_ string, args ...string) error {
				called = true
				if len(args) != 9 || !slices.Equal(args[:7], p.Args) || args[7] != "/Out" || !filepath.IsAbs(args[8]) {
					t.Fatal(args)
				}
				if tc.log != "missing" {
					if err := os.WriteFile(args[8], []byte(tc.log), 0600); err != nil {
						t.Fatal(err)
					}
				}
				if tc.fail {
					return errors.New("failed")
				}
				return nil
			})
			if (err == nil) != tc.ok || called != (tc.answer != "") || strings.Contains(out.String(), "secret") {
				t.Fatal(err, out.String())
			}
		}
	}
}
