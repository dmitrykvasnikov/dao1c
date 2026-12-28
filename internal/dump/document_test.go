package dump

import (
	"os"
	"strings"
	"testing"
)

func TestDocumentFields(t *testing.T) {
	const doc = "ПоступлениеТоваров"
	const path = "Documents/" + doc + ".xml"
	const base = "../../examples/trade-02"
	raw, err := os.ReadFile(base + "/" + path)
	if err != nil {
		t.Fatal(err)
	}
	original := string(raw)
	section := original[strings.Index(original, "<TabularSection") : strings.Index(original, "</TabularSection>")+len("</TabularSection>")]
	for _, tc := range []struct{ label, old, new, selector, want string }{
		{"column only", "", "", "Количество", "поле \"Количество\" не найдено"},
		{"header only", "", "", "Товары.Склад", "не найдено"},
		{"missing section", "", "", "Услуги.Склад", "не найдена"},
		{"duplicate header", "<TabularSection", "<Attribute><Properties><Name>Склад</Name></Properties></Attribute><TabularSection", "Склад", "повтор имени реквизита"},
		{"duplicate column", "<Name>Количество", "<Name>Номенклатура", "Товары.Номенклатура", "повтор имени реквизита"},
		{"duplicate section", section, section + section, "Товары.Количество", "повтор имени табличной части"},
		{"wrong document", doc, "РасходТоваров", "", "Properties/Name"},
		{"no type", "<Type>xs:decimal</Type>", "", "", "нет Type"},
		{"malformed", "</Document>", "", "НетПоля", "ошибка XML"},
	} {
		t.Run(tc.label, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.CopyFS(dir, os.DirFS(base)); err != nil {
				t.Fatal(err)
			}
			put(t, dir, path, strings.Replace(original, tc.old, tc.new, 1))
			got, err := DocumentFields(dir, doc, tc.selector)
			if got != nil || err == nil || !strings.Contains(err.Error(), tc.want) || !strings.Contains(err.Error(), path) {
				t.Fatalf("%v: %v", got, err)
			}
		})
	}
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(base)); err != nil {
		t.Fatal(err)
	}
	// The same name occurs in the header and in two different sections.
	other := strings.Replace(section, "Товары", "Услуги", 1)
	other = strings.Replace(other, "<TabularSection ", `<TabularSection xmlns:cfg="urn:other" `, 1)
	body := strings.Replace(original, section, section+other, 1)
	put(t, dir, path, strings.Replace(body, "<Name>Склад", "<Name>Номенклатура", 1))
	for selector, want := range map[string]string{"Номенклатура": "Склады", "Товары.Номенклатура": "Номенклатура", "Услуги.Номенклатура": ""} {
		fields, err := DocumentFields(dir, doc, selector)
		if err != nil || len(fields) != 1 || len(fields[0].Parts) != 1 {
			t.Fatalf("%s: %v %v", selector, fields, err)
		}
		ref := fields[0].Parts[0].Reference
		if want == "" && ref != nil || want != "" && (ref == nil || ref.Name != want) {
			t.Fatalf("%s: %+v", selector, ref)
		}
	}
}
