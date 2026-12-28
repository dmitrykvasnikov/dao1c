package dump

import (
	"encoding/xml"
	"errors"
	"fmt"
	"slices"
	"strings"
)

var ErrAttributeName = errors.New("укажите имя реквизита, а не путь")

type xmlAttribute struct {
	UUID       string `xml:"uuid,attr"`
	parents    [][]xml.Attr
	NS         []xml.Attr `xml:",any,attr"`
	Properties []struct {
		NS       []xml.Attr    `xml:",any,attr"`
		Names    []string      `xml:"Name"`
		Synonyms []translation `xml:"Synonym>item"`
		Types    []struct {
			NS   []xml.Attr `xml:",any,attr"`
			Text string     `xml:",chardata"`
			// Preserve the order of Type, TypeSet and qualifier groups.
			Parts []struct {
				NS      []xml.Attr `xml:",any,attr"`
				XMLName xml.Name
				Text    string `xml:",chardata"`
				Fields  []struct {
					XMLName xml.Name
					Text    string     `xml:",chardata"`
					Nested  []struct{} `xml:",any"`
				} `xml:",any"`
			} `xml:",any"`
		} `xml:"Type"`
	} `xml:"Properties"`
}

type AttributeInfo struct {
	VersionMatched bool
	UUID           string
	Synonym        *string
	Parts          []TypePart
}

type TypePart struct {
	Kind, Value string
	Qualifiers  []Qualifier
	Reference   *CatalogReference
}

type Qualifier struct{ Name, Value string }

// CatalogAttribute reads the XML description and checks catalog references against this snapshot.
func CatalogAttribute(dir, catalog, name string) (AttributeInfo, error) {
	if !identifier.MatchString(name) {
		return AttributeInfo{}, ErrAttributeName
	}
	set, err := loadAttributes(dir, catalog)
	if err != nil {
		return AttributeInfo{}, err
	}
	i := slices.Index(set.names, name)
	if i < 0 {
		return AttributeInfo{}, fmt.Errorf("%q: собственный реквизит %q не найден", set.catalog.XMLPath, name)
	}
	return set.card(i)
}

type attributeSet struct {
	catalog catalogData
	names   []string
	refs    *referenceIndex
}

func loadAttributes(dir, catalog string) (attributeSet, error) {
	refs := &referenceIndex{targets: make(map[string]*referenceTarget)}
	c, err := checkedCatalog(dir, catalog, refs)
	if err != nil {
		return attributeSet{}, err
	}
	return c.attributeSet(refs)
}

func (c catalogData) attributeSet(refs *referenceIndex) (attributeSet, error) {
	names, err := attributeNames(c.XMLPath, c.attributes)
	if err != nil {
		return attributeSet{}, err
	}
	return attributeSet{catalog: c, names: names, refs: refs}, nil
}

func (set attributeSet) card(i int) (AttributeInfo, error) {
	c, name := set.catalog, set.names[i]
	a := c.attributes[i]
	path := c.XMLPath + ": " + name
	matched, err := c.children.match(path, "Catalog."+c.Name+".Attribute."+name, a.UUID)
	if err != nil {
		return AttributeInfo{}, err
	}
	return a.card(path, set.refs, matched != nil)
}

func (a xmlAttribute) card(path string, refs *referenceIndex, matched bool) (AttributeInfo, error) {
	var synonyms []translation
	typeCount, owner := 0, 0
	for j, p := range a.Properties {
		synonyms = append(synonyms, p.Synonyms...)
		if len(p.Types) > 0 {
			owner = j
			typeCount += len(p.Types)
		}
	}
	synonym, err := russianSynonym(path, synonyms)
	if err != nil {
		return AttributeInfo{}, err
	}
	if typeCount != 1 {
		return AttributeInfo{}, fmt.Errorf("%q: требуется один Properties/Type", path)
	}
	props := a.Properties[owner]
	typ := props.Types[0]
	if strings.TrimSpace(typ.Text) != "" {
		return AttributeInfo{}, fmt.Errorf("%q: неожиданный текст в Properties/Type", path)
	}
	card := AttributeInfo{UUID: a.UUID, Synonym: synonym, VersionMatched: matched}
	hasType := false
	for _, node := range typ.Parts {
		part := TypePart{Kind: node.XMLName.Local}
		switch {
		case part.Kind == "Type" || part.Kind == "TypeSet":
			if strings.TrimSpace(node.Text) == "" || len(node.Fields) > 0 {
				return AttributeInfo{}, fmt.Errorf("%q: требуется текст %s", path, part.Kind)
			}
			part.Value = node.Text
			if part.Kind == "Type" {
				scopes := append([][]xml.Attr{node.NS, typ.NS, props.NS, a.NS}, a.parents...)
				part.Reference = refs.resolve(node.Text, scopes)
			}
			hasType = true
		case strings.HasSuffix(part.Kind, "Qualifiers"):
			if strings.TrimSpace(node.Text) != "" {
				return AttributeInfo{}, fmt.Errorf("%q: неожиданный текст в %s", path, part.Kind)
			}
			for _, f := range node.Fields {
				if len(f.Nested) > 0 {
					return AttributeInfo{}, fmt.Errorf("%q: вложенный квалификатор %s не поддерживается", path, f.XMLName.Local)
				}
				part.Qualifiers = append(part.Qualifiers, Qualifier{Name: f.XMLName.Local, Value: f.Text})
			}
		default:
			return AttributeInfo{}, fmt.Errorf("%q: элемент Properties/Type/%s не поддерживается", path, part.Kind)
		}
		card.Parts = append(card.Parts, part)
	}
	if !hasType {
		return AttributeInfo{}, fmt.Errorf("%q: нет Type или TypeSet в Properties/Type", path)
	}
	return card, nil
}
