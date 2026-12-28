package main

import (
	"os"
	"strings"
	"testing"
)

func TestAccumulationRegisterCLI(t *testing.T) {
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS("../../examples/trade-02")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(dir+"/AccumulationRegisters", 0700); err != nil {
		t.Fatal(err)
	}
	write := func(file, text string) {
		t.Helper()
		if err := os.WriteFile(dir+"/"+file+".xml", []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	check := func(name string, code int, parts ...string) {
		t.Helper()
		var out, stderr strings.Builder
		got := runCLI([]string{"dump", "accumulation-register-info", dir, name}, &out, &stderr)
		if got != code || code != 0 && out.Len() != 0 || code == 0 && stderr.Len() != 0 {
			t.Fatalf("code %d: %s / %s", got, out.String(), stderr.String())
		}
		for _, part := range parts {
			if !strings.Contains(out.String()+stderr.String(), part) {
				t.Fatalf("missing %q: %s / %s", part, out.String(), stderr.String())
			}
		}
	}
	const cfg = `<MetaDataObject><Configuration><Properties><DefaultLanguage>Language.Русский</DefaultLanguage></Properties><ChildObjects><Catalog>Склады</Catalog><Document>А</Document><Document>Б</Document><AccumulationRegister>Остатки</AccumulationRegister></ChildObjects></Configuration></MetaDataObject>`
	const reg = `<MetaDataObject xmlns:cfg="http://v8.1c.ru/8.1/data/enterprise/current-config"><AccumulationRegister><Properties><Name>Остатки</Name><RegisterType>Balance</RegisterType></Properties><ChildObjects>
 <Dimension><Properties><Name>Склад</Name><Type><Type>cfg:CatalogRef.Склады</Type></Type></Properties></Dimension>
 <Resource><Properties><Name>Вес</Name><Type><Type>xs:decimal</Type></Type></Properties></Resource>
 </ChildObjects></AccumulationRegister></MetaDataObject>`
	const item = `<r:Item i:type="r:MDObjectRef">AccumulationRegister.Остатки</r:Item>`
	doc := func(name, items string) string {
		return `<MetaDataObject xmlns:r="http://v8.1c.ru/8.3/xcf/readable" xmlns:i="http://www.w3.org/2001/XMLSchema-instance"><Document><Properties><Name>` + name + `</Name><Posting>Allow</Posting><RegisterRecords>` + items + `</RegisterRecords></Properties></Document></MetaDataObject>`
	}
	const name = "Остатки"
	const path = "AccumulationRegisters/Остатки"
	check("../Остатки", 2)
	check(name, 1, "Configuration.xml")
	write("Configuration", cfg)
	write(path, reg)
	write("Documents/А", doc("А", item))
	check(name, 1, "Documents/Б.xml")
	write("Documents/Б", doc("Б", item))
	check(name, 0, "RegisterType: Balance", "Dimension[Склад]", "Справочник.Склады", "Resource[Вес]", "xs:decimal", "документов: 2", "Documents/А.xml", "Documents/Б.xml", "Posting: Allow", "не подтверждает запись")
	write("Documents/А", doc("А", strings.Replace(item, "AccumulationRegister", "InformationRegister", 1)))
	write("Documents/Б", doc("Б", ""))
	check(name, 0, "документов: 0")
	for _, bad := range []string{doc("В", item), doc("Б", item+item), doc("Б", strings.Replace(item, "r:MDObjectRef", "x:MDObjectRef", 1)), doc("Б", "<Unknown/>"), "<"} {
		write("Documents/Б", bad)
		check(name, 1, "Documents/Б.xml")
	}
	write("Documents/Б", doc("Б", item))
	for _, bad := range []string{strings.Replace(reg, "Вес", "Склад", 1), strings.Replace(reg, "xs:decimal", "", 1), strings.Replace(reg, name, "Другой", 1)} {
		write(path, bad)
		check(name, 1, path)
	}
	write(path, reg)
	write("Configuration", strings.Replace(cfg, "<Document>Б", "<Document>А", 1))
	check(name, 1, "Configuration.xml")
}
