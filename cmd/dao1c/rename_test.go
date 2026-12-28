package main

import (
	"strings"
	"testing"
)

// E08 baseline: each runCLI call reads the current files, not a saved index.
func TestCatalogAttributeRenameCLI(t *testing.T) {
	dir := cliSnapshot(t)
	write := setupCatalogCLI(t, dir)
	write("Configuration.xml", `<MetaDataObject><Configuration><Properties><DefaultLanguage>Language.English</DefaultLanguage></Properties>
 <ChildObjects><Catalog>Товары</Catalog><Catalog>Бренды</Catalog></ChildObjects></Configuration></MetaDataObject>`)
	write("Catalogs/Бренды.xml", `<MetaDataObject><Catalog uuid="22222222-2222-3333-4444-555555555555">
 <Properties><Name>Бренды</Name></Properties><InternalInfo><GeneratedType name="CatalogRef.Бренды" category="Ref"/></InternalInfo></Catalog></MetaDataObject>`)
	const catalogID = "11111111-2222-3333-4444-555555555555"
	const attrID = "12345678-1234-1234-1234-123456789abc"
	const oldName, newName = "Марка", "Бренд"
	const file = "Catalogs/Товары.xml"
	const catalog = `<MetaDataObject xmlns:c="http://v8.1c.ru/8.1/data/enterprise/current-config"><Catalog uuid="` + catalogID + `">
 <Properties><Name>Товары</Name></Properties><ChildObjects><Attribute uuid="` + attrID + `"><Properties>
 <Name>Марка</Name><Type><Type>c:CatalogRef.Бренды</Type></Type></Properties></Attribute></ChildObjects></Catalog></MetaDataObject>`
	const info = `<ConfigDumpInfo format="Hierarchical"><ConfigVersions><Metadata name="Catalog.Товары" id="` + catalogID + `">
 <Metadata name="Catalog.Товары.Attribute.Марка" id="` + attrID + `"/></Metadata></ConfigVersions></ConfigDumpInfo>`

	check := func(name, absent, status string) {
		t.Helper()
		success := func(cmd, object, want string, extra ...string) {
			t.Helper()
			args := append([]string{"dump", cmd, dir, object}, extra...)
			var out, stderr strings.Builder
			code := runCLI(args, &out, &stderr)
			got := strings.Join(strings.Fields(out.String()), " ")
			if code != 0 || stderr.Len() != 0 || got != want {
				t.Fatalf("%v: code %d, stderr %q, got %q, want %q", args, code, stderr.String(), got, want)
			}
		}
		success("catalog-attributes", "Товары", name)
		success("catalog-attribute-info", "Товары", `Справочник: Товары Реквизит: `+name+` Синоним (ru): нет элемента UUID: `+attrID+` ConfigVersions: `+status+` Properties/Type: Type: "c:CatalogRef.Бренды" Целевой объект: Справочник.Бренды XML: Catalogs/Бренды.xml Связь: подтверждена`, name)
		success("catalog-refs", "Товары", `Реквизит Type Целевой объект Связь `+name+` "c:CatalogRef.Бренды" Справочник.Бренды подтверждена`)
		success("catalog-backrefs", "Бренды", `Справочник-источник Реквизит Type Товары `+name+` "c:CatalogRef.Бренды"`)
		var out, stderr strings.Builder
		code := runCLI([]string{"dump", "catalog-attribute-info", dir, "Товары", absent}, &out, &stderr)
		if code != 1 || out.Len() != 0 || !strings.Contains(stderr.String(), `"`+file+`": собственный реквизит "`+absent+`" не найден`) {
			t.Fatalf("%s: code %d, stdout %q, stderr %q", absent, code, out.String(), stderr.String())
		}
	}
	const matched = "UUID реквизита совпадает"
	write(file, catalog)
	write("ConfigDumpInfo.xml", info)
	check(oldName, newName, matched)

	// The old record has the same UUID but no longer matches by full name.
	write(file, strings.Replace(catalog, oldName, newName, 1))
	check(newName, oldName, "нет записи о реквизите, UUID не сверён")
	write("ConfigDumpInfo.xml", strings.Replace(info, oldName, newName, 1))
	check(newName, oldName, matched)

	write(file, catalog)
	write("ConfigDumpInfo.xml", info)
	check(oldName, newName, matched)
}
