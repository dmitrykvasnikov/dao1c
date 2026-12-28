package platform

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestNoInstallations(t *testing.T) {
	opt := t.TempDir()
	for _, dir := range []string{"1cv8/common/8.5.1.1", "1cv8/x86_64/8.5.1", "1cv8/x86_64/8.5.1.1-old"} {
		if err := os.MkdirAll(filepath.Join(opt, dir), 0755); err != nil {
			t.Fatal(err)
		}
	}
	got, err := listUnder(opt)
	if err != nil || len(got) != 0 {
		t.Fatalf("got %v, %v", got, err)
	}
}

func TestListUnder(t *testing.T) {
	opt := t.TempDir()
	full := filepath.Join(opt, "1cv8/x86_64/8.5.1.1529")
	partial := filepath.Join(opt, "1cv8/x86_64/8.3.2.1")
	training := filepath.Join(opt, "1cv8t/i386/8.3.27.1508")
	for _, dir := range []string{training, full, filepath.Join(partial, "1cv8c")} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	for path, mode := range map[string]os.FileMode{
		full + "/1cv8c": 0755, full + "/1cv8": 0755, full + "/other": 0755,
		partial + "/1cv8": 0644, training + "/1cv8t": 0755, training + "/1cv8ct": 0755, training + "/1cv8st": 0755,
	} {
		if err := os.WriteFile(path, nil, mode); err != nil {
			t.Fatal(err)
		}
	}
	got, err := listUnder(opt)
	if err != nil {
		t.Fatal(err)
	}
	want := []Candidate{
		{partial, "x86_64", "8.3.2.1", nil},
		{full, "x86_64", "8.5.1.1529", []string{"1cv8", "1cv8c"}},
		{training, "i386", "8.3.27.1508", []string{"1cv8ct", "1cv8st", "1cv8t"}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}
