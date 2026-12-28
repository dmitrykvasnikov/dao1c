package dump

import (
	"reflect"
	"strings"
	"testing"
)

const attrID = "12345678-1234-1234-1234-123456789abc"

func attributeSample(t *testing.T, id, props, extra string) string {
	t.Helper()
	children := `<ChildObjects xmlns:v8="urn:v8"><Attribute uuid="` + id + `"><Properties><Name>Цена</Name>` + props + `</Properties></Attribute>` + extra + `</ChildObjects>`
	return catalogSample(t, catalogChild, strings.Replace(catalogElement, "</Catalog>", children+"</Catalog>", 1), catalogRecord)
}

func TestCatalogAttribute(t *testing.T) {
	const props = `<Synonym><v8:item><v8:lang>en</v8:lang><v8:content>Price</v8:content></v8:item><v8:item><v8:lang>ru</v8:lang><v8:content>Цена товара</v8:content></v8:item></Synonym>
 <Type><v8:Type>xs:decimal</v8:Type><v8:TypeSet>cfg:SomeSet</v8:TypeSet><v8:Type>xs:string</v8:Type>
 <v8:NumberQualifiers><v8:Digits>15</v8:Digits><v8:FractionDigits>0</v8:FractionDigits></v8:NumberQualifiers>
 <v8:StringQualifiers><v8:Length/></v8:StringQualifiers></Type>`
	dir := attributeSample(t, attrID, props, `<TabularSection><ChildObjects><Attribute><Properties><Name>Цена</Name></Properties></Attribute></ChildObjects></TabularSection>`)
	synonym := "Цена товара"
	want := AttributeInfo{UUID: attrID, Synonym: &synonym, Parts: []TypePart{
		{Kind: "Type", Value: "xs:decimal"}, {Kind: "TypeSet", Value: "cfg:SomeSet"}, {Kind: "Type", Value: "xs:string"},
		{Kind: "NumberQualifiers", Qualifiers: []Qualifier{{"Digits", "15"}, {"FractionDigits", "0"}}},
		{Kind: "StringQualifiers", Qualifiers: []Qualifier{{"Length", ""}}},
	}}
	if got, err := CatalogAttribute(dir, "Товары", "Цена"); err != nil || !reflect.DeepEqual(got, want) {
		t.Fatal(got, err)
	}
	if _, err := CatalogAttribute(dir, "Товары", "цена"); err == nil {
		t.Fatal("case mismatch")
	}
	put(t, dir, "Z.xml", "<")
	if _, err := CatalogAttribute(dir, "Товары", "Цена"); err == nil {
		t.Fatal("broken XML")
	}
}

func TestCatalogAttributeErrors(t *testing.T) {
	const ok = `<Type><v8:Type>xs:boolean</v8:Type></Type>`
	const ru = `<item><lang>ru</lang><content/></item>`
	for _, tc := range []struct{ id, props, extra, problem string }{
		{"bad", ok, "", "UUID"},
		{attrID, ok + `<Synonym>` + ru + ru + `</Synonym>`, "", "Synonym"},
		{attrID, "", "", "Properties/Type"},
		{attrID, ok + ok, "", "Properties/Type"},
		{attrID, `<Type><v8:TypeSet/></Type>`, "", "TypeSet"},
		{attrID, `<Type><v8:Type>x</v8:Type><Other/></Type>`, "", "Other"},
		{attrID, `<Type><v8:NumberQualifiers/></Type>`, "", "нет Type"},
		{attrID, `<Type><v8:Type>x</v8:Type><NumberQualifiers><Digits><X/></Digits></NumberQualifiers></Type>`, "", "Digits"},
		{attrID, ok, `<Attribute><Properties><Name>Цена</Name></Properties></Attribute>`, "повтор"},
	} {
		dir := attributeSample(t, tc.id, tc.props, tc.extra)
		if got, err := CatalogAttribute(dir, "Товары", "Цена"); err == nil || !strings.Contains(err.Error(), tc.problem) || !reflect.DeepEqual(got, AttributeInfo{}) {
			t.Fatal(tc.problem, got, err)
		}
		if tc.extra == "" {
			if names, err := CatalogAttributes(dir, "Товары"); err != nil || len(names) != 1 {
				t.Fatal(names, err)
			}
		}
	}
}

func TestAttributeVersionScope(t *testing.T) {
	const entry = `<Metadata name="Catalog.Товары.Attribute.Цена" id="` + attrID + `"/>`
	const owner = `<Metadata name="Catalog.Товары" id="` + moduleID + `">`
	const other = `<Metadata name="Catalog.Другой">` + entry + `</Metadata>`
	const sibling = `<Metadata name="Catalog.Товары.Attribute.Другая" id="other"/>`
	for _, tc := range []struct {
		name, records string
		matched       bool
		problem       string
	}{
		{"absent owner", entry + other, false, ""},
		{"wrong level", entry + owner + `<Metadata name="section">` + entry + `</Metadata></Metadata>`, false, ""},
		{"other owner", other + owner + sibling + `</Metadata>`, false, ""},
		{"case sensitive name", owner + strings.Replace(entry, "Цена", "цена", 1) + `</Metadata>`, false, ""},
		{"exact scope", other + owner + sibling + strings.Replace(entry, attrID, strings.ToUpper(attrID), 1) + `</Metadata>`, true, ""},
		{"duplicate", owner + entry + entry + `</Metadata>`, false, "повтор"},
		{"mismatch", owner + strings.Replace(entry, attrID, moduleID, 1) + `</Metadata>`, false, "несовпадение"},
		{"missing id", owner + strings.Replace(entry, ` id="`+attrID+`"`, "", 1) + `</Metadata>`, false, "несовпадение"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := attributeSample(t, attrID, `<Type><v8:Type>xs:decimal</v8:Type></Type>`, "")
			put(t, dir, "ConfigDumpInfo.xml", `<ConfigDumpInfo format="Hierarchical"><ConfigVersions>`+tc.records+`</ConfigVersions></ConfigDumpInfo>`)
			a, err := CatalogAttribute(dir, "Товары", "Цена")
			if tc.problem != "" {
				if err == nil || !strings.Contains(err.Error(), tc.problem) || !reflect.DeepEqual(a, AttributeInfo{}) {
					t.Fatal(a, err)
				}
			} else if err != nil || a.VersionMatched != tc.matched || a.UUID != attrID {
				t.Fatal(a, err)
			}
			if names, err := CatalogAttributes(dir, "Товары"); err != nil || len(names) != 1 || names[0] != "Цена" {
				t.Fatal(names, err)
			}
		})
	}
}
