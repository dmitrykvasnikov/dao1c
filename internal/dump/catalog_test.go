package dump

import (
	"slices"
	"strings"
	"testing"
)

const (
	catalogPath    = "Catalogs/Товары.xml"
	catalogModule  = "Catalogs/Товары/Ext/ObjectModule.BsL"
	catalogChild   = `<Catalog>Товары</Catalog>`
	catalogElement = `<Catalog uuid="` + moduleID + `"><Properties><Name>Товары</Name></Properties></Catalog>`
	catalogRecord  = `<Metadata name="Catalog.Товары" id="` + moduleID + `"/>`
)

func catalogSample(t *testing.T, children, element, records string) string {
	t.Helper()
	dir := sample(t)
	put(t, dir, "Configuration.xml", `<MetaDataObject><Configuration><Properties><DefaultLanguage>Language.Русский</DefaultLanguage></Properties><ChildObjects>`+children+`</ChildObjects></Configuration></MetaDataObject>`)
	put(t, dir, "ConfigDumpInfo.xml", `<ConfigDumpInfo format="Hierarchical"><ConfigVersions>`+records+`<Metadata name="Catalog.Товары.ObjectModule" id="other"/></ConfigVersions></ConfigDumpInfo>`)
	if element != "" {
		put(t, dir, catalogPath, `<MetaDataObject xmlns="urn:test">`+element+`</MetaDataObject>`)
	}
	return dir
}

func TestCatalog(t *testing.T) {
	for _, records := range []string{"", catalogRecord} {
		dir := catalogSample(t, catalogChild, catalogElement, records)
		want := CatalogInfo{Name: "Товары", XMLPath: catalogPath, UUID: moduleID, VersionMatched: records != ""}
		put(t, dir, "Catalogs/Товары/Ext/ManagerModule.bsl", "")
		put(t, dir, "Catalogs/Другой/Ext/ObjectModule.bsl", "")
		for _, path := range []string{"", catalogModule} {
			if path != "" {
				put(t, dir, path, "\xff")
			}
			want.ModulePath = path
			if got, err := Catalog(dir, "Товары"); err != nil || got != want {
				t.Fatal(got, err)
			}
		}
		put(t, dir, "Z.xml", "<")
		if got, err := Catalog(dir, "Товары"); err == nil || got != (CatalogInfo{}) {
			t.Fatal(got, err)
		}
	}
}

func TestCatalogErrors(t *testing.T) {
	for _, tc := range []struct{ children, element, records, want string }{
		{"", catalogElement, "", "ChildObjects"},
		{catalogChild + catalogChild, catalogElement, "", "ChildObjects"},
		{catalogChild, "", "", catalogPath},
		{catalogChild, catalogElement + catalogElement, "", "одним Catalog"},
		{catalogChild, strings.ReplaceAll(catalogElement, "Товары", "товары"), "", "Name"},
		{catalogChild, strings.ReplaceAll(catalogElement, "<Name>", "<Name>Товары</Name><Name>"), "", "Name"},
		{catalogChild, strings.ReplaceAll(catalogElement, moduleID, "bad"), "", "UUID"},
		{catalogChild, catalogElement, strings.ReplaceAll(catalogRecord, moduleID, "bad"), "UUID"},
		{catalogChild, catalogElement, catalogRecord + catalogRecord, "повтор"},
	} {
		dir := catalogSample(t, tc.children, tc.element, tc.records)
		if got, err := Catalog(dir, "Товары"); err == nil || !strings.Contains(err.Error(), tc.want) || got != (CatalogInfo{}) {
			t.Errorf("%s: %v %v", tc.want, got, err)
		}
	}
}

func TestCatalogs(t *testing.T) {
	dir := catalogSample(t, catalogChild+catalogChild+`<Catalog>БезФайлов</Catalog>`, catalogElement, catalogRecord+catalogRecord)
	for file, text := range map[string]string{
		catalogModule: "\xff",
		"Catalogs/Модуль/Ext/ObjectModule.bsl":       "",
		"Catalogs/Мимо/Ext/ManagerModule.bsl":        "",
		"Catalogs/Мимо/Forms/A/Ext/ObjectModule.bsl": "",
		"Catalogs/Мимо/Forms/A.xml":                  "<Form/>",
		"Catalogs/Другой.xml":                        `<MetaDataObject>` + catalogElement + `</MetaDataObject>`,
		"Catalogs/Корень.xml":                        `<Other>` + catalogElement + `</Other>`,
		"Catalogs/Я.xml":                             `<MetaDataObject><Catalog><Properties><Name>Я</Name></Properties></Catalog></MetaDataObject>`,
		"CommonModules/Пример.xml":                   "<Other/>",
	} {
		put(t, dir, file, text)
	}
	want := []ModulePresence{
		{Name: "БезФайлов", Declarations: 1},
		{Name: "Другой", HasXML: true},
		{Name: "Корень", HasXML: true},
		{Name: "Модуль", BSLFiles: 1},
		{Name: "Товары", Declarations: 2, HasXML: true, NameMatched: true, BSLFiles: 1},
		{Name: "Я", HasXML: true, NameMatched: true},
	}
	if got, err := Catalogs(dir); err != nil || !slices.Equal(got, want) {
		t.Fatal(got, err)
	}
	put(t, dir, "Z.xml", "<")
	if got, err := Catalogs(dir); err == nil || got != nil {
		t.Fatal(got, err)
	}
}

func TestCatalogProperties(t *testing.T) {
	const props = `<Hierarchical>true</Hierarchical><CodeType>Number</CodeType><CodeLength>0</CodeLength><DescriptionLength>42</DescriptionLength><DefaultPresentation>AsCode</DefaultPresentation>`
	element := strings.Replace(catalogElement, "</Properties>", props+`</Properties><ChildObjects><Attribute><Properties><CodeLength>99</CodeLength></Properties></Attribute></ChildObjects>`, 1)
	dir := catalogSample(t, catalogChild, element, "")
	c, err := Catalog(dir, "Товары")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, want string
		got        *string
	}{
		{"Hierarchical", "true", c.Hierarchical},
		{"CodeType", "Number", c.CodeType},
		{"CodeLength", "0", c.CodeLength},
		{"DescriptionLength", "42", c.DescriptionLength},
		{"DefaultPresentation", "AsCode", c.DefaultPresentation},
	} {
		if tc.got == nil || *tc.got != tc.want {
			t.Errorf("%s: expected %q", tc.name, tc.want)
		}
		tag := "<" + tc.name + ">" + tc.want + "</" + tc.name + ">"
		dup := strings.Replace(element, tag, tag+tag, 1)
		put(t, dir, catalogPath, `<MetaDataObject>`+dup+`</MetaDataObject>`)
		if got, err := Catalog(dir, "Товары"); err == nil || !strings.Contains(err.Error(), "Properties/"+tc.name) || got != (CatalogInfo{}) {
			t.Errorf("%s: %v %v", tc.name, got, err)
		}
		if rows, err := Catalogs(dir); err != nil || len(rows) != 1 || !rows[0].NameMatched {
			t.Fatal(rows, err)
		}
	}
}

func TestCatalogSynonym(t *testing.T) {
	const en = `<v8:item><v8:lang>en</v8:lang><v8:content>Goods</v8:content></v8:item>`
	const ru = `<v8:item><v8:lang>ru</v8:lang><v8:content>Наши товары</v8:content></v8:item>`
	for _, tc := range []struct {
		name, items, want string
		missing, invalid  bool
	}{
		{"multilingual", en + ru, "Наши товары", false, false},
		{"other language", en, "", true, false},
		{"empty", strings.Replace(ru, "Наши товары", "", 1), "", false, false},
		{"two translations", ru + ru, "", false, true},
		{"two languages", strings.Replace(ru, "ru</v8:lang>", "en</v8:lang><v8:lang>ru</v8:lang>", 1), "", false, true},
		{"two contents", strings.Replace(ru, "</v8:item>", "<v8:content/></v8:item>", 1), "", false, true},
		{"no content", `<v8:item><v8:lang>ru</v8:lang></v8:item>`, "", false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			element := strings.Replace(catalogElement, "</Properties>", `<Synonym xmlns:v8="urn:v8">`+tc.items+`</Synonym></Properties>`, 1)
			dir := catalogSample(t, catalogChild, element, "")
			c, err := Catalog(dir, "Товары")
			if tc.invalid {
				if err == nil || !strings.Contains(err.Error(), "Synonym") || c != (CatalogInfo{}) {
					t.Fatal(c, err)
				}
				if rows, err := Catalogs(dir); err != nil || len(rows) != 1 || !rows[0].NameMatched {
					t.Fatal(rows, err)
				}
				return
			}
			if err != nil || (c.Synonym == nil) != tc.missing || (!tc.missing && *c.Synonym != tc.want) {
				t.Fatal(c, err)
			}
		})
	}
}

func TestCatalogAttributes(t *testing.T) {
	const first = `<Attribute><Properties><Name>Цена</Name></Properties></Attribute>`
	const nested = `<TabularSection><ChildObjects>` + first + `</ChildObjects></TabularSection>`
	const second = `<Attribute><Properties><Name>Артикул</Name></Properties></Attribute>`
	element := func(children string) string {
		return strings.Replace(catalogElement, "</Catalog>", `<ChildObjects>`+children+`</ChildObjects></Catalog>`, 1)
	}
	dir := catalogSample(t, catalogChild, element(first+nested+second+`<StandardAttribute/>`), catalogRecord)
	if got, err := CatalogAttributes(dir, "Товары"); err != nil || !slices.Equal(got, []string{"Цена", "Артикул"}) {
		t.Fatal(got, err)
	}
	put(t, dir, "Z.xml", "<")
	if got, err := CatalogAttributes(dir, "Товары"); err == nil || got != nil {
		t.Fatal(got, err)
	}
	for _, bad := range []string{first, `<Attribute/>`, strings.Replace(second, "Артикул", "", 1), strings.Replace(second, "Артикул", "../X", 1), strings.Replace(second, "Артикул", "A</Name><Name>B", 1)} {
		dir := catalogSample(t, catalogChild, element(first+bad), catalogRecord)
		if got, err := CatalogAttributes(dir, "Товары"); err == nil || got != nil {
			t.Fatal(bad, got, err)
		}
		if _, err := Catalog(dir, "Товары"); err != nil {
			t.Fatal(err)
		}
	}
	dir = catalogSample(t, catalogChild, element(first), catalogRecord+catalogRecord)
	if got, err := CatalogAttributes(dir, "Товары"); err == nil || got != nil {
		t.Fatal(got, err)
	}
}
