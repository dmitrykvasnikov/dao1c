package launch

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/dmitrykvasnikov/dao1c/internal/infobase"
	"github.com/dmitrykvasnikov/dao1c/internal/platform"
)

func TestBuild(t *testing.T) {
	cs := []platform.Candidate{{Dir: "full", PathVersion: "8.5.1.1", Executables: []string{"1cv8c", "1cv8"}}, {Dir: "training", PathVersion: "8.3.1.2", Executables: []string{"1cv8t"}}}
	file := infobase.Entry{File: "/example/моя база", Version: "8.5.1.1"}
	server := infobase.Entry{Server: "srv.example:1541", Ref: "demo"}
	for _, tc := range []struct {
		action                  string
		e                       infobase.Entry
		number, want            int
		mode, target, mask, exe string
	}{
		{"open", file, 0, 1, "ENTERPRISE", "/F/example/моя база", "/F<каталог>", "1cv8"},
		{"designer", file, 2, 2, "DESIGNER", "/F/example/моя база", "/F<каталог>", "1cv8t"},
		{"designer", server, 1, 1, "DESIGNER", `/Ssrv.example:1541\demo`, `/S<сервер>\<база>`, "1cv8"},
		{"open", server, 1, 1, "ENTERPRISE", `/Ssrv.example:1541\demo`, `/S<сервер>\<база>`, "1cv8"},
	} {
		p, err := Build(tc.action, tc.e, cs, tc.number)
		if err != nil {
			t.Fatal(err)
		}
		if p.Number != tc.want || p.Program != filepath.Join(cs[tc.want-1].Dir, tc.exe) {
			t.Fatal(p)
		}
		if !slices.Equal(p.Preview(), []string{tc.mode, tc.mask, "/Lru", "/VLru_RU"}) || !slices.Equal(p.Args, []string{tc.mode, tc.target, "/Lru", "/VLru_RU"}) {
			t.Fatal(p)
		}
	}
}

func TestRejected(t *testing.T) {
	c := platform.Candidate{PathVersion: "8.5.1.1", Executables: []string{"1cv8"}}
	cs := []platform.Candidate{c, c, {PathVersion: "8.3.1.2", Executables: []string{"1cv8c"}}}
	for _, v := range []string{"", "8.5", "8.5.1.1", "8.5.1.2", "8.3.1.2"} {
		if _, err := Build("open", infobase.Entry{File: "/example", Version: v}, cs, 0); err == nil {
			t.Errorf("accepted %q", v)
		}
	}
	for _, e := range []infobase.Entry{{}, {Server: "srv"}, {File: "/example", Ref: "demo"}, {Server: `srv\demo`, Ref: "demo"}} {
		if _, err := Build("designer", e, cs, 1); err == nil {
			t.Errorf("accepted %+v", e)
		}
	}
	if _, err := Build("open", infobase.Entry{File: "/example"}, cs, 4); err == nil {
		t.Fatal("accepted missing platform")
	}
}

func TestBatchPreview(t *testing.T) {
	cs := []platform.Candidate{{Dir: "full", PathVersion: "8.5.1.1", Executables: []string{"1cv8"}}, {Dir: "other", Executables: []string{"1cv8t"}}}
	file := infobase.Entry{File: "/example/моя база", Version: "8.5.1.1"}
	server := infobase.Entry{Server: "srv.example:1541", Ref: "demo"}
	for action, tail := range map[string][]string{
		"check": {"/CheckConfig", "-ThinClient", "-Server"},
		"dump":  {"/DumpConfigToFiles", "<каталог выгрузки>", "-Format", "Hierarchical"},
	} {
		t.Run(action, func(t *testing.T) {
			for _, tc := range []struct {
				entry        infobase.Entry
				number       int
				target, mask string
			}{
				{file, 0, "/F/example/моя база", "/F<каталог>"},
				{server, 1, `/Ssrv.example:1541\demo`, `/S<сервер>\<база>`},
			} {
				p, err := Build(action, tc.entry, cs, tc.number)
				if err != nil {
					t.Fatal(err)
				}
				want := []string{"DESIGNER", tc.mask, "/Lru", "/VLru_RU"}
				want = append(want, tail...)
				want = append(want, "/Out", "<журнал>")
				if p.Action != action || p.Number != 1 || !slices.Equal(p.Preview(), want) {
					t.Fatal(p)
				}
				want[1] = tc.target
				if action == "dump" {
					want[5] = "путь с пробелами"
					want[9] = "файл журнала"
					if !slices.Equal(p.DumpArgs(want[5], want[9]), want) {
						t.Fatal(p.Args)
					}
				} else if !slices.Equal(p.Args, want[:len(want)-2]) {
					t.Fatal(p.Args)
				}
			}
			if _, err := Build(action, server, cs, 0); err == nil {
				t.Fatal("accepted missing Version")
			}
			if _, err := Build(action, file, cs, 2); err == nil {
				t.Fatal("accepted 1cv8t")
			}
		})
	}
}
