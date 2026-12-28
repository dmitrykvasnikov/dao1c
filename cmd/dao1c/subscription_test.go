package main

import (
	"os"
	"strings"
	"testing"
)

func TestSubscriptionCLI(t *testing.T) {
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS("../../examples/e09")); err != nil {
		t.Fatal(err)
	}
	run := func(code int, cmd string, args ...string) string {
		t.Helper()
		var out, stderr strings.Builder
		got := runCLI(append([]string{"dump", cmd, dir}, args...), &out, &stderr)
		if got != code || (stderr.Len() == 0) != (code == 0) || code != 0 && out.Len() != 0 {
			t.Fatalf("%s %v: %d %q %q", cmd, args, got, out.String(), stderr.String())
		}
		return out.String()
	}
	const path = "EventSubscriptions/ПроверкаСклада.xml"
	const target = "CommonModules/ДвиженияТоваров/Ext/Module.bsl"
	const want = `"EventSubscriptions/ПроверкаСклада.xml": Event=BeforeWrite Handler="CommonModule.ДвиженияТоваров.ПроверитьСклад"
  Source/TypeSet="cfg:DocumentObject"
`
	if got := run(0, "subscriptions", "BeforeWrite"); got != want {
		t.Fatal(got)
	}
	if got := run(0, "find", "ПроверитьСклад"); strings.Count(got, "\n") != 1 || !strings.HasPrefix(got, target+":16: Процедура ") {
		t.Fatal(got)
	}
	checkMethod := func() {
		t.Helper()
		if got := run(0, "methods", "ПроверитьСклад"); got != `"`+target+`":16-22: Процедура ПроверитьСклад`+"\n" {
			t.Fatal(got)
		}
	}
	checkMethod()
	body := run(0, "module-source", "ДвиженияТоваров", "16", "22")
	for _, s := range []string{"РежимПроведения) Экспорт", "ДокументОбъект.РасходТоваров", "ЗначениеЗаполнено(Источник.Склад)", "Отказ = Истина;"} {
		if !strings.Contains(body, s) {
			t.Fatal(body)
		}
	}
	b, err := os.ReadFile(dir + "/" + path)
	if err != nil {
		t.Fatal(err)
	}
	replace := func(old, new string) {
		t.Helper()
		if err := os.WriteFile(dir+"/"+path, []byte(strings.ReplaceAll(string(b), old, new)), 0600); err != nil {
			t.Fatal(err)
		}
	}
	replace("BeforeWrite", "OnWrite")
	if got := run(0, "subscriptions", "BeforeWrite"); got != "Совпадений нет.\n" {
		t.Fatal(got)
	}
	if got := run(0, "subscriptions", "OnWrite"); got != strings.ReplaceAll(want, "BeforeWrite", "OnWrite") {
		t.Fatal(got)
	}
	checkMethod()
	replace("</Source>", "<v8:Type>cfg:CatalogObject.Склады</v8:Type></Source>")
	if got := run(0, "subscriptions", "BeforeWrite"); got != want+"  Source/Type=\"cfg:CatalogObject.Склады\"\n" {
		t.Fatal(got)
	}
	run(2, "subscriptions", "BeforeWrite()")
	for _, bad := range []struct{ old, new string }{
		{"</Event>", "</Event><Event>OnWrite</Event>"}, {"ПроверкаСклада", "Другая"}, {"<Handler>", "<Handler/><Handler>"}, {"v8:TypeSet", "v8:Unknown"}, {"cfg:DocumentObject", strings.Repeat("x", maxOutputBytes)}, {"</Source>", ""},
	} {
		replace(bad.old, bad.new)
		run(1, "subscriptions", "BeforeWrite")
	}
	if err := os.Remove(dir + "/" + path); err != nil {
		t.Fatal(err)
	}
	run(1, "subscriptions", "BeforeWrite")
}
