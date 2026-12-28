package dump

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestModuleSource(t *testing.T) {
	dir := moduleSample(t)
	for _, tc := range []struct {
		data        string
		first, last int
		want        []string
		diagnostic  string
	}{
		{"\ufeffПервая\r\n\r\nКонец\r\n", 1, 3, []string{"Первая", "", "Конец"}, ""},
		{"начало\nтекст\nконец", 2, 3, []string{"текст", "конец"}, ""},
		{"одна\n\xff", 1, 1, []string{"одна"}, ""},
		{"одна\n\xff", 1, 2, nil, "UTF-8"},
		{"одна\n", 1, 2, nil, "всего строк: 1"},
		{"\ufeff", 1, 1, nil, "всего строк: 0"},
		{strings.Repeat("x", 70000), 1, 1, nil, `Module.BsL":1`},
		{strings.Repeat("\n", 100), 1, 100, make([]string, 100), ""},
	} {
		put(t, dir, moduleBSL, tc.data)
		got, err := ModuleSource(dir, "Пример", tc.first, tc.last)
		if !slices.Equal(got, tc.want) || (err == nil) != (tc.diagnostic == "") || (err != nil && !strings.Contains(err.Error(), tc.diagnostic)) {
			t.Fatal(got, err)
		}
	}
	put(t, dir, moduleXML, `<MetaDataObject/>`)
	if lines, err := ModuleSource(dir, "Пример", 1, 1); err == nil || lines != nil {
		t.Fatal(lines, err)
	}
}

func TestFindModuleLines(t *testing.T) {
	dir := moduleSample(t)
	put(t, dir, moduleBSL, "\ufeffЁж(1). ЁЖ(1).\r\n\r\nеж(1).\r\n// ёж(1).")
	got, err := FindModuleLines(dir, "Пример", "ёЖ(1).")
	want := []SourceLine{{moduleBSL, 1, "Ёж(1). ЁЖ(1)."}, {moduleBSL, 4, "// ёж(1)."}}
	if err != nil || got.Total != 2 || !slices.Equal(got.Lines, want) {
		t.Fatal(got, err)
	}
	for _, query := range []string{"", " ", "a\nb", "a\r", "\xff"} {
		if _, err := FindModuleLines(dir, "Пример", query); err != ErrFindText {
			t.Fatal(query, err)
		}
	}
	put(t, dir, moduleBSL, strings.Repeat("X\n", 103))
	got, err = FindModuleLines(dir, "Пример", "x")
	if err != nil || got.Total != 103 || len(got.Lines) != 100 || got.Lines[99].Number != 100 {
		t.Fatal(got, err)
	}
	put(t, dir, moduleBSL, strings.Repeat("X\n", 103)+"\xff")
	if got, err := FindModuleLines(dir, "Пример", "x"); err == nil || got.Total != 0 || len(got.Lines) != 0 {
		t.Fatal(got, err)
	}
}

func TestFindLines(t *testing.T) {
	dir := sample(t)
	if got, err := FindLines(dir, "a"); err != nil || got.Total != 0 {
		t.Fatal(got, err)
	}
	const form = "Documents/А/Forms/Форма/Ext/Form/Module.bsl"
	const object = "Documents/А/Ext/ObjectModule.BSL"
	put(t, dir, form, "\n// Найти()")
	put(t, dir, object, "Найти() Найти()\n")
	put(t, dir, moduleBSL, "\ufeff\r\nНАЙТИ()")
	put(t, dir, "ignored.bsl.bak", "\xff")
	want := []SourceLine{{moduleBSL, 2, "НАЙТИ()"}, {object, 1, "Найти() Найти()"}, {form, 2, "// Найти()"}}
	if got, err := FindLines(dir, "найти()"); err != nil || got.Total != 3 || !slices.Equal(got.Lines, want) {
		t.Fatal(got, err)
	}
	put(t, dir, moduleBSL, strings.Repeat("найти()\n", 99))
	if got, err := FindLines(dir, "найти()"); err != nil || got.Total != 101 || len(got.Lines) != 100 || got.Lines[99].Path != object {
		t.Fatal(got, err)
	}
	put(t, dir, form, "\xff")
	if got, err := FindLines(dir, "найти()"); err == nil || !strings.Contains(err.Error(), form) || got.Total != 0 || got.Lines != nil {
		t.Fatal(got, err)
	}
}

func TestSource(t *testing.T) {
	dir := sample(t)
	const form = "Documents/А/Forms/Моя форма/Ext/Form/Module.bsl"
	const object = "Documents/А/Ext/ObjectModule.BSL"
	put(t, dir, form, "\ufeffТекст\r\n\r\nКонец")
	put(t, dir, object, "строка\nвторая\n\xff")
	if got, err := Source(dir, form, 2, 3); err != nil || !slices.Equal(got, []string{"", "Конец"}) {
		t.Fatal(got, err)
	}
	if got, err := Source(dir, object, 2, 2); err != nil || !slices.Equal(got, []string{"вторая"}) {
		t.Fatal(got, err)
	}
	for _, path := range []string{"", "../outside.bsl", "./" + form, "Documents/../" + object, filepath.ToSlash(filepath.Join(dir, object)), "Configuration.xml"} {
		if got, err := Source(dir, path, 1, 1); err != ErrSourcePath || got != nil {
			t.Fatal(path, got, err)
		}
	}
	for _, path := range []string{strings.ToLower(object), strings.TrimSuffix(object, ".BSL") + ".bsl", "missing.bsl"} {
		if got, err := Source(dir, path, 1, 1); err == nil || !strings.Contains(err.Error(), "не найден") || got != nil {
			t.Fatal(path, got, err)
		}
	}
	if got, err := Source(dir, object, 1, 3); err == nil || got != nil {
		t.Fatal(got, err)
	}
	put(t, dir, "Я.xml", "<broken>")
	if got, err := Source(dir, form, 1, 1); err == nil || got != nil {
		t.Fatal(got, err)
	}
}

func TestSourceRejectLink(t *testing.T) {
	dir := sample(t)
	outside := t.TempDir()
	put(t, outside, "target.bsl", "outside")
	if err := os.Symlink(filepath.Join(outside, "target.bsl"), filepath.Join(dir, "link.bsl")); err != nil {
		t.Skip(err)
	}
	if got, err := Source(dir, "link.bsl", 1, 1); err == nil || got != nil {
		t.Fatal(got, err)
	}
}
