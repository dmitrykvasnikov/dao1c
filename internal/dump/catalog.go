package dump

import (
	"encoding/xml"
	"errors"
	"fmt"
)

var ErrCatalogName = errors.New("укажите имя справочника, а не путь")

type CatalogInfo struct {
	Name, UUID, XMLPath, ModulePath string
	VersionMatched                  bool
	// XML text; nil means the element was absent.
	Synonym, Hierarchical, CodeType, CodeLength, DescriptionLength, DefaultPresentation *string
}

type catalogObject struct {
	XMLName  xml.Name
	NS       []xml.Attr `xml:",any,attr"`
	Catalogs []struct {
		NS        []xml.Attr      `xml:",any,attr"`
		Generated []generatedType `xml:"InternalInfo>GeneratedType"`
		Children  []struct {
			NS         []xml.Attr     `xml:",any,attr"`
			Attributes []xmlAttribute `xml:"Attribute"`
		} `xml:"ChildObjects"`
		UUID                string        `xml:"uuid,attr"`
		Names               []string      `xml:"Properties>Name"`
		Synonyms            []translation `xml:"Properties>Synonym>item"`
		Hierarchical        []string      `xml:"Properties>Hierarchical"`
		CodeType            []string      `xml:"Properties>CodeType"`
		CodeLength          []string      `xml:"Properties>CodeLength"`
		DescriptionLength   []string      `xml:"Properties>DescriptionLength"`
		DefaultPresentation []string      `xml:"Properties>DefaultPresentation"`
	} `xml:"Catalog"`
}

func (o *catalogObject) single() bool {
	return o != nil && o.XMLName.Local == "MetaDataObject" && len(o.Catalogs) == 1
}

func (o *catalogObject) matches(name string) bool {
	if !o.single() {
		return false
	}
	names := o.Catalogs[0].Names
	return len(names) == 1 && names[0] == name
}

func scanCatalogs(dir string, sel inventorySelection) (*inventory[catalogObject], error) {
	return scanInventory[catalogObject](dir, "Catalogs/", "/Ext/ObjectModule", func(cfg declarations) []string { return cfg.Catalogs }, sel)
}

// Catalogs reports presence, not completeness or validity of a catalog card.
func Catalogs(dir string) ([]ModulePresence, error) {
	q, err := scanCatalogs(dir, inventorySelection{})
	if err != nil {
		return nil, err
	}
	return q.rows((*catalogObject).matches), nil
}

// Catalog matches only files encountered by verify. ObjectModule.bsl is optional.
func Catalog(dir, name string) (CatalogInfo, error) {
	c, err := checkedCatalog(dir, name, nil)
	return c.CatalogInfo, err
}

type catalogData struct {
	CatalogInfo
	attributes []xmlAttribute
	children   versionRecords
}

func checkedCatalog(dir, name string, refs *referenceIndex) (catalogData, error) {
	if !identifier.MatchString(name) {
		return catalogData{}, ErrCatalogName
	}
	var other func(string) any
	if refs != nil {
		other = refs.target
	}
	q, err := scanCatalogs(dir, inventorySelection{only: name, other: other, versions: true})
	if err != nil {
		return catalogData{}, err
	}
	if refs != nil {
		refs.finish(q)
	}
	return catalogCard(q, name, q.info.Versions)
}

func catalogCard(q *inventory[catalogObject], name string, versions versionRecords) (catalogData, error) {
	e := q.entry(name)
	base := "Catalogs/" + name
	path := base + ".xml"
	module := base + "/Ext/ObjectModule"
	count, paths, object := e.declarations, e.paths, e.object
	if count != 1 {
		return catalogData{}, fmt.Errorf("Configuration.xml: найдено записей ChildObjects/Catalog для %q: %d, нужна одна", name, count)
	}
	if !object.single() {
		return catalogData{}, fmt.Errorf("%q: нужен файл с одним Catalog", path)
	}
	obj := object.Catalogs[0]
	if !object.matches(name) {
		return catalogData{}, fmt.Errorf("%q: требуется один Name, совпадающий с именем справочника", path)
	}
	matched, err := versions.match(path, "Catalog."+name, obj.UUID)
	if err != nil {
		return catalogData{}, err
	}
	c := CatalogInfo{Name: name, UUID: obj.UUID, XMLPath: path, VersionMatched: matched != nil}
	c.Synonym, err = russianSynonym(path, obj.Synonyms)
	if err != nil {
		return catalogData{}, err
	}
	for _, prop := range []struct {
		name   string
		values []string
		dst    **string
	}{
		{"Hierarchical", obj.Hierarchical, &c.Hierarchical},
		{"CodeType", obj.CodeType, &c.CodeType},
		{"CodeLength", obj.CodeLength, &c.CodeLength},
		{"DescriptionLength", obj.DescriptionLength, &c.DescriptionLength},
		{"DefaultPresentation", obj.DefaultPresentation, &c.DefaultPresentation},
	} {
		if len(prop.values) > 1 {
			return catalogData{}, fmt.Errorf("%q: повтор свойства Catalog/Properties/%s", path, prop.name)
		}
		if len(prop.values) == 1 {
			*prop.dst = &prop.values[0]
		}
	}
	if len(paths) > 1 {
		return catalogData{}, fmt.Errorf("%s.bsl: найдено файлов: %d, ожидалось не более одного", module, len(paths))
	}
	if len(paths) == 1 {
		c.ModulePath = paths[0]
	}
	data := catalogData{CatalogInfo: c}
	for _, group := range obj.Children {
		parents := [][]xml.Attr{group.NS, obj.NS, object.NS}
		for _, a := range group.Attributes {
			a.parents = parents
			data.attributes = append(data.attributes, a)
		}
	}
	if matched != nil {
		data.children = matched.Children
	}
	return data, nil
}

// CatalogAttributes lists direct attributes in catalog XML order, not table columns.
func CatalogAttributes(dir, name string) ([]string, error) {
	c, err := checkedCatalog(dir, name, nil)
	if err != nil {
		return nil, err
	}
	return attributeNames(c.XMLPath, c.attributes)
}

func attributeNames(path string, attrs []xmlAttribute) ([]string, error) {
	names := make([]string, 0, len(attrs))
	seen := make(map[string]bool, len(attrs))
	for i, a := range attrs {
		var values []string
		for _, p := range a.Properties {
			values = append(values, p.Names...)
		}
		if len(values) != 1 || !identifier.MatchString(values[0]) {
			return nil, fmt.Errorf("%q: у реквизита №%d требуется одно корректное имя Properties/Name", path, i+1)
		}
		n := values[0]
		if seen[n] {
			return nil, fmt.Errorf("%q: повтор имени реквизита %q", path, n)
		}
		seen[n] = true
		names = append(names, n)
	}
	return names, nil
}

func russianSynonym(path string, items []translation) (*string, error) {
	var value *string
	for _, item := range items {
		if !item.isRussian() {
			continue
		}
		if value != nil || len(item.Lang) != 1 || len(item.Content) != 1 {
			return nil, fmt.Errorf("%q: Properties/Synonym: для ru нужна одна запись с одним lang и одним content", path)
		}
		value = &item.Content[0]
	}
	return value, nil
}
