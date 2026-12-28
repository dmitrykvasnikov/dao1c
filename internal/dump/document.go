package dump

import (
	"encoding/xml"
	"errors"
	"fmt"
	"strings"
)

var ErrDocumentField = errors.New("укажите имя документа и при необходимости Реквизит или ТабличнаяЧасть.Колонка")

type documentObject struct {
	XMLName   xml.Name
	NS        []xml.Attr `xml:",any,attr"`
	Documents []struct {
		NS       []xml.Attr `xml:",any,attr"`
		Names    []string   `xml:"Properties>Name"`
		Children []struct {
			NS         []xml.Attr     `xml:",any,attr"`
			Attributes []xmlAttribute `xml:"Attribute"`
			Sections   []struct {
				NS       []xml.Attr `xml:",any,attr"`
				Names    []string   `xml:"Properties>Name"`
				Children []struct {
					NS         []xml.Attr     `xml:",any,attr"`
					Attributes []xmlAttribute `xml:"Attribute"`
				} `xml:"ChildObjects"`
			} `xml:"TabularSection"`
		} `xml:"ChildObjects"`
	} `xml:"Document"`
}

type DocumentField struct {
	Section, Name, Source string
	Parts                 []TypePart
}

type fieldScope struct {
	name  string
	attrs []xmlAttribute
}

func (s *fieldScope) add(attrs []xmlAttribute, parents ...[]xml.Attr) {
	for _, a := range attrs {
		a.parents = parents
		s.attrs = append(s.attrs, a)
	}
}

// DocumentFields reads direct header attributes and direct section columns.
// An unqualified selector never searches sections. Empty selects all fields.
func DocumentFields(dir, name, selector string) ([]DocumentField, error) {
	section, field, qualified := strings.Cut(selector, ".")
	if !qualified {
		section, field = "", selector
	}
	if !identifier.MatchString(name) || qualified && !identifier.MatchString(section) || selector != "" && !identifier.MatchString(field) {
		return nil, ErrDocumentField
	}
	path := "Documents/" + name + ".xml"
	scopes, refs, err := loadDocument(dir, name, path)
	if err != nil {
		return nil, err
	}
	foundSection := false
	var result []DocumentField
	for _, scope := range scopes {
		if scope.name == section {
			foundSection = true
		}
		source := "Document/ChildObjects/"
		if scope.name != "" {
			source += "TabularSection[" + scope.name + "]/ChildObjects/"
		}
		names, err := attributeNames(path+": "+source, scope.attrs)
		if err != nil {
			return nil, err
		}
		for i, n := range names {
			if selector != "" && (scope.name != section || n != field) {
				continue
			}
			src := source + "Attribute[" + n + "]"
			card, err := scope.attrs[i].card(path+": "+src, refs, false)
			if err != nil {
				return nil, err
			}
			result = append(result, DocumentField{Section: scope.name, Name: n, Source: src, Parts: card.Parts})
		}
	}
	if qualified && !foundSection {
		return nil, fmt.Errorf("%q: табличная часть %q не найдена", path, section)
	}
	if selector != "" && len(result) == 0 {
		return nil, fmt.Errorf("%q: поле %q не найдено", path, selector)
	}
	return result, nil
}

func loadDocument(dir, name, path string) ([]fieldScope, *referenceIndex, error) {
	var obj documentObject
	var cfg declarations
	refs, err := verifyWithCatalogs(dir, &cfg, func(file string) any {
		if file == path {
			return &obj
		}
		return &struct{}{}
	})
	if err != nil {
		return nil, nil, err
	}
	count := 0
	for _, n := range cfg.Documents {
		if n == name {
			count++
		}
	}
	if count != 1 {
		return nil, nil, fmt.Errorf("Configuration.xml: найдено записей ChildObjects/Document для %q: %d, нужна одна", name, count)
	}
	if obj.XMLName.Local != "MetaDataObject" || len(obj.Documents) != 1 {
		return nil, nil, fmt.Errorf("%q: нужен файл с одним Document", path)
	}
	doc := obj.Documents[0]
	if len(doc.Names) != 1 || doc.Names[0] != name {
		return nil, nil, fmt.Errorf("%q: требуется один Properties/Name, совпадающий с именем документа", path)
	}
	scopes := []fieldScope{{}}
	seen := map[string]bool{}
	for _, group := range doc.Children {
		scopes[0].add(group.Attributes, group.NS, doc.NS, obj.NS)
		for _, s := range group.Sections {
			if len(s.Names) != 1 || !identifier.MatchString(s.Names[0]) {
				return nil, nil, fmt.Errorf("%q: требуется одно корректное имя TabularSection/Properties/Name", path)
			}
			n := s.Names[0]
			if seen[n] {
				return nil, nil, fmt.Errorf("%q: повтор имени табличной части %q", path, n)
			}
			seen[n] = true
			scope := fieldScope{name: n}
			for _, cols := range s.Children {
				scope.add(cols.Attributes, cols.NS, s.NS, group.NS, doc.NS, obj.NS)
			}
			scopes = append(scopes, scope)
		}
	}
	return scopes, refs, nil
}
