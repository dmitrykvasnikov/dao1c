package main

import (
	"os"
	"strings"
	"testing"
)

func TestDocumentAdoptionCLI(t *testing.T) {
	const base = "../../examples/e09"
	const name = "РасходТоваров"
	const module = "Documents/РасходТоваров/Ext/ObjectModule.bsl"
	const annotation = `&После("ОбработкаПроведения")`
	ext := t.TempDir()
	if err := os.CopyFS(ext, os.DirFS("../../examples/e09-cfe")); err != nil {
		t.Fatal(err)
	}
	check := func(code int, args []string, want ...string) {
		t.Helper()
		var out, stderr strings.Builder
		got := runCLI(append([]string{"dump"}, args...), &out, &stderr)
		if got != code || (stderr.Len() == 0) != (code == 0) || code != 0 && out.Len() != 0 {
			t.Fatalf("%v: %d %q %q", args, got, out.String(), stderr.String())
		}
		for _, s := range want {
			if !strings.Contains(out.String()+stderr.String(), s) {
				t.Fatalf("%v: нет %q в %q %q", args, s, out.String(), stderr.String())
			}
		}
	}
	pair := []string{"document-adoption", base, ext, name}
	check(0, pair, base, ext, "UUID=bbbbbbbb-", "UUID=cccccccc-", "ObjectBelonging=Adopted ExtendedConfigurationObject=bbbbbbbb-", module)
	check(0, []string{"methods", base, "ОбработкаПроведения"}, module+`":3-6:`)
	check(0, []string{"source", base, module, "3", "6"}, "ДвиженияТоваров.ЗаполнитьРасход")
	find := []string{"find", ext, annotation}
	method := []string{"methods", ext, "Контроль_ОбработкаПроведения"}
	check(0, find, module+":3: "+annotation)
	check(0, method, module+`":4-8:`)
	check(0, []string{"source", ext, module, "3", "8"}, "3: "+annotation, "Товары.Количество() = 0", "Отказ = Истина;")
	replace := func(file, old, new string) {
		t.Helper()
		path := ext + "/" + file
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(b), old) {
			t.Fatal(old)
		}
		if err := os.WriteFile(path, []byte(strings.Replace(string(b), old, new, 1)), 0600); err != nil {
			t.Fatal(err)
		}
	}
	const xml = "Documents/РасходТоваров.xml"
	replace(xml, "bbbbbbbb-", "aaaaaaaa-")
	check(1, pair, "не подтверждено заимствование")
	check(0, find, module+":3: "+annotation)
	replace(xml, "aaaaaaaa-", "bbbbbbbb-")
	replace(module, annotation, "")
	check(0, pair, "ObjectBelonging=Adopted")
	check(0, find, "Совпадений нет.")
	check(0, method, module+`":4-8:`)
	if err := os.Remove(ext + "/" + module); err != nil {
		t.Fatal(err)
	}
	check(0, pair, "Модуль объекта: нет по ожидаемому пути")
	replace(xml, "Adopted", "")
	check(1, pair, "ObjectBelonging")
	check(1, []string{"document-adoption", base, ext + "/missing", name}, "расширение")
	check(2, []string{"document-adoption", base, ext, "../x"})
}
