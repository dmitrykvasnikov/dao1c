package dump

import (
	"slices"
	"strings"
	"testing"
)

func TestCatalogReference(t *testing.T) {
	const decl = `<Catalog>Бренды</Catalog>`
	const gen = `<GeneratedType name="CatalogRef.Бренды" category="Ref"/>`
	const doc = `<MetaDataObject><Catalog><InternalInfo>` + gen + `</InternalInfo><Properties><Name>Бренды</Name></Properties></Catalog></MetaDataObject>`
	const path = "Catalogs/Бренды.xml"
	const source = `<ChildObjects xmlns:alias="` + currentConfig + `"><Attribute uuid="` + attrID + `"><Properties><Name>Марка</Name><Type>
 <Type>xs:string</Type><Type>alias:CatalogRef.Бренды</Type><TypeSet>alias:CatalogRef.Бренды</TypeSet>
 <Type xmlns:alias="urn:other">alias:CatalogRef.Бренды</Type><Type>cfg:CatalogRef.Бренды</Type>
 <Type xmlns:alias="` + currentConfig + `">alias:CatalogRef.Бренды</Type></Type></Properties></Attribute></ChildObjects>`
	yes := CatalogReference{Name: "Бренды", XMLPath: path}
	no, amb := CatalogReference{}, CatalogReference{Ambiguous: true}
	for _, tc := range []struct {
		label, decl, doc string
		want             CatalogReference
	}{
		{"alias", decl, doc, yes}, {"missing XML", decl, "", no}, {"missing declaration", "", doc, no},
		{"duplicate declaration", decl + decl, doc, amb}, {"duplicate generated", decl, strings.Replace(doc, gen, gen+gen, 1), amb},
		{"wrong category", decl, strings.Replace(doc, `"Ref"`, `"Object"`, 1), no},
		{"wrong name", decl, strings.Replace(doc, ">Бренды<", ">Другое<", 1), no},
		{"wrong generated", decl, strings.Replace(doc, "CatalogRef.Бренды", "CatalogRef.Другое", 1), no},
		{"another file", decl, doc, amb},
	} {
		t.Run(tc.label, func(t *testing.T) {
			dir := catalogSample(t, catalogChild+tc.decl, strings.Replace(catalogElement, "</Catalog>", source+"</Catalog>", 1), catalogRecord)
			if tc.doc != "" {
				put(t, dir, path, tc.doc)
			}
			if tc.label == "another file" {
				put(t, dir, "Catalogs/Extra.xml", doc)
			}
			info, err := CatalogAttribute(dir, "Товары", "Марка")
			if err != nil || len(info.Parts) != 6 {
				t.Fatal(info, err)
			}
			for i, p := range info.Parts {
				if i == 1 || i == 5 {
					if p.Reference == nil || *p.Reference != tc.want {
						t.Fatalf("part %d: %+v want %+v", i, p.Reference, tc.want)
					}
				} else if p.Reference != nil {
					t.Fatalf("unexpected link: %+v", p)
				}
			}
		})
	}
}

func TestCatalogRefs(t *testing.T) {
	const extra = `<TabularSection><ChildObjects><Attribute><Properties><Name>Колонка</Name><Type><Type>cfg:CatalogRef.Другой</Type></Type></Properties></Attribute></ChildObjects></TabularSection>`
	const children = `<ChildObjects xmlns:cfg="` + currentConfig + `">
 <Attribute uuid="` + attrID + `"><Properties><Name>Цвет</Name><Type><Type>xs:string</Type><Type>cfg:CatalogRef.Нет</Type><Type>cfg:CatalogRef.Бренды</Type><TypeSet>cfg:CatalogRef.Нет</TypeSet></Type></Properties></Attribute>` + extra + `
 <Attribute uuid="11111111-2222-3333-4444-555555555555"><Properties><Name>Автор</Name><Type><Type>cfg:CatalogRef.Повтор</Type></Type></Properties></Attribute></ChildObjects>`
	dir := catalogSample(t, catalogChild+`<Catalog>Бренды</Catalog><Catalog>Повтор</Catalog><Catalog>Повтор</Catalog>`, strings.Replace(catalogElement, "</Catalog>", children+"</Catalog>", 1), catalogRecord)
	put(t, dir, "Catalogs/Бренды.xml", `<MetaDataObject><Catalog><Properties><Name>Бренды</Name></Properties><InternalInfo><GeneratedType name="CatalogRef.Бренды" category="Ref"/></InternalInfo></Catalog></MetaDataObject>`)
	want := []CatalogLink{
		{"Цвет", "cfg:CatalogRef.Нет", CatalogReference{}},
		{"Цвет", "cfg:CatalogRef.Бренды", CatalogReference{Name: "Бренды", XMLPath: "Catalogs/Бренды.xml"}},
		{"Автор", "cfg:CatalogRef.Повтор", CatalogReference{Ambiguous: true}},
	}
	if got, err := CatalogRefs(dir, "Товары"); err != nil || !slices.Equal(got, want) {
		t.Fatal(got, err)
	}
}

func TestCatalogBackrefs(t *testing.T) {
	const declarations = catalogChild + `<Catalog>Ярлыки</Catalog><Catalog>Бренды</Catalog>`
	const gen = `<GeneratedType name="CatalogRef.Бренды" category="Ref"/>`
	const doc = `<MetaDataObject xmlns:c="` + currentConfig + `"><Catalog uuid="11111111-2222-3333-4444-555555555555"><Properties><Name>Бренды</Name></Properties><InternalInfo>` + gen + `</InternalInfo><ChildObjects>
 <Attribute uuid="` + attrID + `"><Properties><Name>Родитель</Name><Type><Type>c:CatalogRef.Бренды</Type></Type></Properties></Attribute></ChildObjects></Catalog></MetaDataObject>`
	const children = `<ChildObjects xmlns:x="` + currentConfig + `"><Attribute uuid="aaaaaaaa-1234-1234-1234-123456789abc"><Properties><Name>Партнёр</Name><Type>
 <Type>xs:string</Type><Type>x:CatalogRef.Нет</Type><Type>x:CatalogRef.Бренды</Type><Type xmlns:x="urn:other">x:CatalogRef.Бренды</Type><TypeSet>x:CatalogRef.Бренды</TypeSet></Type></Properties></Attribute>
 <Attribute uuid="bbbbbbbb-1234-1234-1234-123456789abc"><Properties><Name>Автор</Name><Type><Type>x:CatalogRef.Бренды</Type></Type></Properties></Attribute></ChildObjects>`
	dir := catalogSample(t, declarations, strings.Replace(catalogElement, "</Catalog>", children+"</Catalog>", 1), catalogRecord)
	put(t, dir, "Catalogs/Бренды.xml", doc)
	other := strings.NewReplacer("<Name>Бренды</Name>", "<Name>Ярлыки</Name>", gen, "", "11111111-", "22222222-", attrID, "33333333-1234-1234-1234-123456789abc").Replace(doc)
	put(t, dir, "Catalogs/Ярлыки.xml", other)
	want := []CatalogBackref{{"Бренды", "Родитель", "c:CatalogRef.Бренды"}, {"Товары", "Партнёр", "x:CatalogRef.Бренды"}, {"Товары", "Автор", "x:CatalogRef.Бренды"}, {"Ярлыки", "Родитель", "c:CatalogRef.Бренды"}}
	if got, err := CatalogBackrefs(dir, "Бренды"); err != nil || !slices.Equal(got, want) {
		t.Fatal(got, err)
	}
	// A bad later source must not leave the earlier rows visible.
	for _, broken := range []string{strings.Replace(other, "<Type>c:CatalogRef.Бренды</Type>", "", 1), strings.Replace(other, "Ярлыки", "Нет", 1)} {
		put(t, dir, "Catalogs/Ярлыки.xml", broken)
		if got, err := CatalogBackrefs(dir, "Бренды"); err == nil || got != nil {
			t.Fatal(got, err)
		}
	}
	put(t, dir, "Catalogs/Ярлыки.xml", other)
	put(t, dir, "ConfigDumpInfo.xml", `<ConfigDumpInfo format="Hierarchical"><ConfigVersions><Metadata name="Catalog.Товары" id="bad"/></ConfigVersions></ConfigDumpInfo>`)
	if got, err := CatalogBackrefs(dir, "Бренды"); err == nil || got != nil || !strings.Contains(err.Error(), "UUID") {
		t.Fatal(got, err)
	}
}

func TestCatalogBackrefsVersions(t *testing.T) {
	const id = "abcdef01-2222-3333-4444-555555555555"
	const target = `<MetaDataObject><Catalog uuid="` + id + `"><Properties><Name>Ярлыки</Name></Properties><InternalInfo><GeneratedType name="CatalogRef.Ярлыки" category="Ref"/></InternalInfo></Catalog></MetaDataObject>`
	const good = `<Metadata name="Catalog.Ярлыки" id="ABCDEF01-2222-3333-4444-555555555555"/>`
	const bad = `<Metadata name="Catalog.Ярлыки" id="bad"/>`
	const other = `<Metadata name="Catalog.ярлыки"/><Metadata name="Document.Ярлыки"/><Metadata name="Catalog.Нет"/>`
	const source = `<Metadata name="Catalog.Товары" id="bad"/>`
	const attr = `<ChildObjects><Attribute uuid="` + attrID + `"><Properties><Name>Цена</Name><Type><Type>xs:decimal</Type></Type></Properties></Attribute></ChildObjects>`
	const nested = `<Metadata name="Catalog.Товары" id="` + moduleID + `"><Metadata name="Catalog.Товары.Attribute.Цена" id="bad"/></Metadata>`
	for _, tc := range []struct{ label, records, want string }{
		{"missing", "", ""},
		{"unrelated duplicates", other + other, ""},
		{"UUID case", good + catalogRecord, ""},
		{"first ID before duplicate", bad + good, `несовпадение UUID для "Catalog.Ярлыки"`},
		{"duplicate before second ID", good + catalogRecord + bad, `повтор записи "Catalog.Ярлыки"`},
		{"target before source", source + bad, `несовпадение UUID для "Catalog.Ярлыки"`},
		{"source duplicate preserves adjacent target", catalogRecord + bad + catalogRecord, `несовпадение UUID для "Catalog.Ярлыки"`},
		{"source duplicate", catalogRecord + good + catalogRecord, `повтор записи "Catalog.Товары"`},
		{"nested ID", nested + good, `несовпадение UUID для "Catalog.Товары.Attribute.Цена"`},
	} {
		t.Run(tc.label, func(t *testing.T) {
			dir := catalogSample(t, catalogChild+`<Catalog>Ярлыки</Catalog>`, strings.Replace(catalogElement, "</Catalog>", attr+"</Catalog>", 1), tc.records)
			put(t, dir, "Catalogs/Ярлыки.xml", target)
			rows, err := CatalogBackrefs(dir, "Ярлыки")
			if tc.want == "" {
				if err != nil || len(rows) != 0 {
					t.Fatal(rows, err)
				}
			} else if err == nil || !strings.Contains(err.Error(), tc.want) || rows != nil {
				t.Fatalf("got %v, %v; want %s", rows, err, tc.want)
			}
		})
	}
}
