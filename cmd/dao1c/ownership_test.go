package main

import (
	"os"
	"strings"
	"testing"
)

func TestCatalogAttributeOwnerCLI(t *testing.T) {
	const base = "../../examples/trade-02"
	const goods, stores = "Номенклатура", "Склады"
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(base)); err != nil {
		t.Fatal(err)
	}
	check := func(code int, args []string, want ...string) string {
		t.Helper()
		var out, stderr strings.Builder
		got := runCLI(append([]string{"dump", args[0], dir}, args[1:]...), &out, &stderr)
		text := out.String() + stderr.String()
		if got != code || code == 0 && stderr.Len() != 0 || code != 0 && out.Len() != 0 {
			t.Fatalf("%v: code %d, stdout %q stderr %q", args, got, out.String(), stderr.String())
		}
		for _, part := range want {
			if !strings.Contains(text, part) {
				t.Fatalf("%v: missing %q in %q", args, part, text)
			}
		}
		return text
	}
	list := func(owner, want string) {
		t.Helper()
		if got := check(0, []string{"catalog-attributes", owner}); got != want+"\n" {
			t.Fatalf("%s: %q, want %q", owner, got, want)
		}
	}
	info := func(owner, field string) []string { return []string{"catalog-attribute-info", owner, field} }
	missing := func(owner string) {
		t.Helper()
		check(1, info(owner, "Артикул"), "Catalogs/"+owner+".xml", `собственный реквизит "Артикул" не найден`)
	}
	article := func(owner, length string) {
		t.Helper()
		check(0, info(owner, "Артикул"), "Справочник: "+owner+"\nРеквизит: Артикул\n", `Type: "xs:string"`, `Length: "`+length+`"`, "UUID не сверён")
	}
	for _, owner := range []string{goods, stores} {
		list(owner, "Собственные реквизиты в XML не найдены.")
		missing(owner)
	}
	// Always rebuild from the original, replacing only the empty children block.
	set := func(owner, children string) {
		t.Helper()
		path := "/Catalogs/" + owner + ".xml"
		raw, err := os.ReadFile(base + path)
		if err != nil {
			t.Fatal(err)
		}
		xml := strings.Replace(string(raw), "<ChildObjects/>", `<ChildObjects xmlns:xs="http://www.w3.org/2001/XMLSchema">`+children+`</ChildObjects>`, 1)
		if err := os.WriteFile(dir+path, []byte(xml), 0600); err != nil {
			t.Fatal(err)
		}
	}
	field := func(id, name, synonym, length string) string {
		return `<Attribute uuid="00000000-0000-4000-8000-0000000000` + id + `"><Properties>
<Name>` + name + `</Name>` + synonym + `
<Type><Type>xs:string</Type><StringQualifiers><Length>` + length + `</Length></StringQualifiers></Type>
</Properties></Attribute>`
	}
	set(goods, field("11", "Артикул", "", "30"))
	const alias = `<Synonym><item><lang>ru</lang><content>Артикул</content></item></Synonym>`
	address := field("12", "Адрес", alias, "150")
	for _, both := range []bool{false, true, false} {
		children := address
		if both {
			children += field("13", "Артикул", "", "12")
		}
		set(stores, children)
		list(goods, "Артикул")
		article(goods, "30")
		check(0, info(stores, "Адрес"), "Реквизит: Адрес", `Синоним (ru): "Артикул"`, `Type: "xs:string"`, `Length: "150"`)
		if both {
			list(stores, "Адрес\nАртикул")
			article(stores, "12")
		} else {
			list(stores, "Адрес")
			missing(stores)
		}
	}
	set(stores, address+"<")
	for _, args := range [][]string{{"catalog-attributes", stores}, info(stores, "Артикул")} {
		if msg := check(1, args, "Catalogs/Склады.xml", "ошибка XML"); strings.Contains(msg, "не найден") {
			t.Fatal(msg)
		}
	}
}
