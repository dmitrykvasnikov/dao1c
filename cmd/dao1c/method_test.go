package main

import (
	"os"
	"strings"
	"testing"
)

func TestMethodRanges(t *testing.T) {
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS("../../examples/trade-02")); err != nil {
		t.Fatal(err)
	}
	write := func(file, text string) {
		t.Helper()
		if err := os.WriteFile(dir+"/"+file+".bsl", []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	check := func(name, want string, code int) {
		t.Helper()
		var out, stderr strings.Builder
		got := runCLI([]string{"dump", "methods", dir, name}, &out, &stderr)
		if got != code || out.String() != want || (stderr.Len() == 0) != (code == 0) {
			t.Fatalf("%d %q %q", got, out.String(), stderr.String())
		}
	}
	write("a", "\ufeff// Процедура Тест()\r\n&НаСервере\r\n Процедура Тест(\r\n А)\r\nС = \"строка\r\n|КонецПроцедуры\";\r\nКонецПроцедуры // ok\r\n")
	write("b", "Async Function ТЕСТ()\nEndFunction;\n")
	check("тест", "\"a.bsl\":3-7: Процедура Тест\n\"b.bsl\":1-2: Function ТЕСТ\n", 0)
	check("тес", "Совпадений нет.\n", 0)
	check("тест()", "", 1)
	for _, bad := range []string{"", "КонецФункции", "Procedure Other()\nEndProcedure", "\xff"} {
		write("b", "Процедура Тест()\n"+bad)
		check("Тест", "", 1)
	}
}

func TestPostingDelegationCLI(t *testing.T) {
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS("../../examples/e09")); err != nil {
		t.Fatal(err)
	}
	run := func(cmd string, args ...string) string {
		t.Helper()
		var out, stderr strings.Builder
		if code := runCLI(append([]string{"dump", cmd, dir}, args...), &out, &stderr); code != 0 || stderr.Len() != 0 {
			t.Fatalf("%s %v: code %d, stderr %q", cmd, args, code, stderr.String())
		}
		return out.String()
	}
	const caller = "Documents/РасходТоваров/Ext/ObjectModule.bsl"
	const target = "CommonModules/ДвиженияТоваров/Ext/Module.bsl"
	const qualified = "ДвиженияТоваров.ЗаполнитьРасход"
	const call = qualified + "(Движения.ТоварыНаСкладах, Дата, Склад, Товары);"
	check := func(prefix, wantCalls string) {
		t.Helper()
		if got := run("methods", "ОбработкаПроведения"); got != `"`+caller+`":3-6: Процедура ОбработкаПроведения`+"\n" {
			t.Fatal(got)
		}
		if got := run("calls", caller, "3", "6"); got != wantCalls {
			t.Fatal(got)
		}
		line := `\t` + prefix + call + "\n"
		if got := run("source", caller, "3", "6"); !strings.Contains(got, `4: \tДвижения.ТоварыНаСкладах.Записывать = Истина;`+"\n5: "+line) {
			t.Fatal(got)
		}
		if got := run("find", qualified); got != caller+":5: "+line {
			t.Fatal(got)
		}
		if got := run("methods", "ЗаполнитьРасход"); got != `"`+target+`":4-13: Процедура ЗаполнитьРасход`+"\n" {
			t.Fatal(got)
		}
	}
	check("", `"`+caller+`":5: кандидат `+qualified+"(\n")
	if got := run("calls", target, "4", "13"); got != `"`+target+`":6: кандидат Набор.Добавить(`+"\n" {
		t.Fatal(got)
	}
	info := run("module-info", "ДвиженияТоваров")
	if !strings.Contains(info, "Сервер: Да") || !strings.Contains(info, "Исходный код: "+target) {
		t.Fatal(info)
	}
	body := run("module-source", "ДвиженияТоваров", "4", "13")
	for _, want := range []string{
		`4: Процедура ЗаполнитьРасход(Набор, Период, Склад, Товары) Экспорт`,
		`6: \t\tДвижение = Набор.Добавить();`,
		`7: \t\tДвижение.ВидДвижения = ВидДвиженияНакопления.Расход;`,
		`11: \t\tДвижение.Количество = СтрокаТоваров.Количество;`,
	} {
		if !strings.Contains(body, want+"\n") {
			t.Fatal(body)
		}
	}

	// Both declarations and the literal search hit survive commenting out the call.
	path := dir + "/" + caller
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(strings.Replace(string(src), call, "// "+call, 1)), 0600); err != nil {
		t.Fatal(err)
	}
	check("// ", "Кандидатов нет.\n")
}

func TestCallRangeCLI(t *testing.T) {
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS("../../examples/e09")); err != nil {
		t.Fatal(err)
	}
	write := func(src string) {
		t.Helper()
		if err := os.WriteFile(dir+"/a.bsl", []byte(src), 0600); err != nil {
			t.Fatal(err)
		}
	}
	check := func(path, first, last string, code int, want string) {
		t.Helper()
		var out, stderr strings.Builder
		got := runCLI([]string{"dump", "calls", dir, path, first, last}, &out, &stderr)
		if got != code || out.String() != want || (stderr.Len() == 0) != (code == 0) {
			t.Fatalf("%s %s-%s: %d %q %q", path, first, last, got, out.String(), stderr.String())
		}
	}
	write("\ufeff" + strings.Join([]string{
		`A.B(); // X.Y()`,
		`С = """X.Y()"" // X.Y()"; М1 . _Имя2 (A.B());`,
		`Т = "X.Y()`,
		`   |""X.Y()"" // X.Y()`,
		`   |X.Y()"; A.B();`,
		`C.`,
		`A.B(); F(); A.B.C(); A.B; 1A.B();`,
		`М1 . // X.Y()`,
		`_Имя2`,
		`();`,
		"\xff",
	}, "\r\n"))
	const none = "Кандидатов нет.\n"
	check("a.bsl", "1", "2", 0, "\"a.bsl\":1: кандидат A.B(\n\"a.bsl\":2: кандидат М1._Имя2(\n\"a.bsl\":2: кандидат A.B(\n")
	check("a.bsl", "3", "4", 0, none)
	check("a.bsl", "4", "5", 0, "\"a.bsl\":5: кандидат A.B(\n")
	check("a.bsl", "7", "7", 0, none)
	check("a.bsl", "8", "9", 0, none)
	check("a.bsl", "9", "10", 0, none)
	check("a.bsl", "8", "10", 0, "\"a.bsl\":8: кандидат М1._Имя2(\n")
	check("a.bsl", "1", "11", 1, "")
	check("a.bsl", "x", "1", 2, "")
	check("a.bsl", "0", "1", 2, "")
	check("a.bsl", "2", "1", 2, "")
	check("a.bsl", "1", "101", 2, "")
	check("../a.bsl", "1", "1", 2, "")
	check("missing.bsl", "1", "1", 1, "")
	write("A.B();")
	check("a.bsl", "1", "2", 1, "")
	write(strings.Repeat("A.B();", 1001))
	check("a.bsl", "1", "1", 1, "")
	write(strings.Repeat("A", 33000) + ".B();")
	check("a.bsl", "1", "1", 1, "")
}
