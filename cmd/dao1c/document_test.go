package main

import (
	"os"
	"strings"
	"testing"
)

func TestDocumentFieldsCLI(t *testing.T) {
	const base = "../../examples/trade-02"
	const name = "ПоступлениеТоваров"
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(base)); err != nil {
		t.Fatal(err)
	}
	check := func(code int, args []string, fragments ...string) string {
		t.Helper()
		var out, stderr strings.Builder
		got := runCLI(append([]string{"dump", "document-fields", dir}, args...), &out, &stderr)
		if got != code || code != 0 && out.Len() != 0 || code == 0 && stderr.Len() != 0 {
			t.Fatalf("%v: code %d, %s / %s", args, got, out.String(), stderr.String())
		}
		text := out.String() + stderr.String()
		for _, part := range fragments {
			if !strings.Contains(text, part) {
				t.Fatalf("%v: missing %q in %s", args, part, text)
			}
		}
		return text
	}
	check(0, []string{name},
		"XML: Documents/ПоступлениеТоваров.xml", "Шапка: Склад",
		"Document/ChildObjects/Attribute[Склад]/Properties/Type",
		`Type: "cfg:CatalogRef.Склады"`, "Catalogs/Склады.xml",
		"Колонка: Товары.Номенклатура",
		"TabularSection[Товары]/ChildObjects/Attribute[Номенклатура]/Properties/Type", "Catalogs/Номенклатура.xml",
		"Колонка: Товары.Количество", `Type: "xs:decimal"`)
	if text := check(0, []string{name, "Товары.Количество"}, "xs:decimal"); strings.Contains(text, "CatalogRef") {
		t.Fatal(text)
	}
	for _, s := range []string{"", ".Склад", "Товары.", "А.Б.В", "../Склад"} {
		check(2, []string{name, s})
	}
	check(2, []string{"../" + name})
	check(1, []string{name, "Количество"}, "не найдено")
	if err := os.Remove(dir + "/Catalogs/Номенклатура.xml"); err != nil {
		t.Fatal(err)
	}
	check(0, []string{name, "Товары.Номенклатура"}, "не подтверждена")
	cfg := dir + "/Configuration.xml"
	raw, err := os.ReadFile(cfg)
	if err != nil {
		t.Fatal(err)
	}
	replace := func(tag string) {
		t.Helper()
		if err := os.WriteFile(cfg, []byte(strings.Replace(string(raw), tag, tag+tag, 1)), 0600); err != nil {
			t.Fatal(err)
		}
	}
	replace("<Catalog>Склады</Catalog>")
	check(0, []string{name, "Склад"}, "неоднозначна")
	replace("<Document>ПоступлениеТоваров</Document>")
	check(1, []string{name}, "Configuration.xml", "ChildObjects/Document")
	if err := os.WriteFile(dir+"/Documents/"+name+".xml", []byte("<"), 0600); err != nil {
		t.Fatal(err)
	}
	check(1, []string{name, "Количество"}, "ошибка XML")
}

func TestDocumentsCLI(t *testing.T) {
	dir := cliSnapshot(t)
	check := func(code int, want string, extra ...string) {
		t.Helper()
		var out, stderr strings.Builder
		got := runCLI(append([]string{"dump", "documents", dir}, extra...), &out, &stderr)
		if got != code || code != 0 && (out.Len() != 0 || !strings.Contains(stderr.String(), want)) || code == 0 && (stderr.Len() != 0 || strings.Join(strings.Fields(out.String()), " ") != want) {
			t.Fatalf("want %d %q; got %d: %s / %s", code, want, got, out.String(), stderr.String())
		}
	}
	check(2, "dump documents", "extra")
	check(0, "Документы не найдены.")
	if err := os.MkdirAll(dir+"/Documents/Расход/Ext", 0700); err != nil {
		t.Fatal(err)
	}
	write := func(path, body string) {
		t.Helper()
		if err := os.WriteFile(dir+"/"+path, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	cfg := func(names ...string) {
		var declarations string
		for _, n := range names {
			declarations += "<Document>" + n + "</Document>"
		}
		write("Configuration.xml", `<MetaDataObject><Configuration><Properties><DefaultLanguage>Language.English</DefaultLanguage></Properties><ChildObjects>`+declarations+`</ChildObjects></Configuration></MetaDataObject>`)
	}
	const nested = `<ChildObjects><TabularSection><Properties><Name>Строки</Name><Synonym><item><lang>ru</lang><content>Вложенный</content></item></Synonym></Properties></TabularSection></ChildObjects>`
	ru := func(label string) string { return `<item><lang>ru</lang><content>` + label + `</content></item>` }
	doc := func(file, name, items string) {
		write("Documents/"+file+".xml", `<MetaDataObject><Document><Properties><Name>`+name+`</Name><Synonym><item><lang>en</lang><content>Other</content></item>`+items+`</Synonym></Properties>`+nested+`</Document></MetaDataObject>`)
	}
	const header = "Имя Объявлений в Configuration.xml XML Синоним (ru) Путь XML Модулей объекта "
	cfg("Расход", "Приход")
	write("Documents/Расход/Ext/ObjectModule.bsl", "")
	doc("Приход", "Приход", "")
	doc("Расход", "Расход", ru(""))
	check(0, header+`Приход 1 имя совпало нет элемента Documents/Приход.xml 0 Расход 1 имя совпало "" Documents/Расход.xml 1`)
	for _, labels := range [][2]string{{"Пополнение", "Выдача"}, {"Выдача", "Пополнение"}} {
		doc("Приход", "Приход", ru(labels[0]))
		doc("Расход", "Расход", ru(labels[1]))
		check(0, header+`Приход 1 имя совпало "`+labels[0]+`" Documents/Приход.xml 0 Расход 1 имя совпало "`+labels[1]+`" Documents/Расход.xml 1`)
	}
	cfg("Нет", "Приход", "Приход", "Ошибка")
	doc("Ошибка", "Другое", ru("Выдача"))
	check(0, header+"Нет 1 нет не проверен — 0 Ошибка 1 имя не подтверждено не проверен Documents/Ошибка.xml 0 Приход 2 имя совпало не проверен Documents/Приход.xml 0 Расход 0 имя совпало не проверен Documents/Расход.xml 1")
	cfg("Расход", "Приход")
	doc("Расход", "Расход", ru("А")+ru("Б"))
	check(1, "Properties/Synonym")
	write("Documents/Расход.xml", "<broken>")
	check(1, "Расход.xml")
}
