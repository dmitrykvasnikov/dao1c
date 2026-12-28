package dump

import (
	"encoding/xml"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
)

var ErrRegisterName = errors.New("укажите имя регистра накопления, а не путь")

type AccumulationRegisterInfo struct {
	Kind                  string
	Dimensions, Resources []RegisterField
	Recorders             []Recorder
}

type RegisterField struct {
	Name  string
	Parts []TypePart
}

type Recorder struct{ Document, Posting string }

type registerObject struct {
	XMLName   xml.Name
	NS        []xml.Attr `xml:",any,attr"`
	Registers []struct {
		NS       []xml.Attr `xml:",any,attr"`
		Names    []string   `xml:"Properties>Name"`
		Kinds    []string   `xml:"Properties>RegisterType"`
		Children []struct {
			NS         []xml.Attr     `xml:",any,attr"`
			Dimensions []xmlAttribute `xml:"Dimension"`
			Resources  []xmlAttribute `xml:"Resource"`
		} `xml:"ChildObjects"`
	} `xml:"AccumulationRegister"`
}

// Read only the document properties needed for the reverse relation.
type recorderObject struct {
	XMLName   xml.Name
	NS        []xml.Attr `xml:",any,attr"`
	Documents []struct {
		NS    []xml.Attr `xml:",any,attr"`
		Props []struct {
			NS      []xml.Attr `xml:",any,attr"`
			Names   []string   `xml:"Name"`
			Posting []string   `xml:"Posting"`
			Records []struct {
				NS    []xml.Attr `xml:",any,attr"`
				Text  string     `xml:",chardata"`
				Items []struct {
					XMLName xml.Name
					NS      []xml.Attr `xml:",any,attr"`
					Type    string     `xml:"http://www.w3.org/2001/XMLSchema-instance type,attr"`
					Value   string     `xml:",chardata"`
					Nested  []struct{} `xml:",any"`
				} `xml:",any"`
			} `xml:"RegisterRecords"`
		} `xml:"Properties"`
	} `xml:"Document"`
}

func (o *recorderObject) lookup(name, target string) (string, error) {
	const readable = "http://v8.1c.ru/8.3/xcf/readable"
	if o == nil || o.XMLName.Local != "MetaDataObject" || len(o.Documents) != 1 || len(o.Documents[0].Props) != 1 {
		return "", errors.New("нужен файл с одним Document/Properties")
	}
	doc := o.Documents[0]
	p := doc.Props[0]
	if len(p.Names) != 1 || p.Names[0] != name ||
		len(p.Posting) != 1 || (p.Posting[0] != "Allow" && p.Posting[0] != "Deny") ||
		len(p.Records) != 1 || strings.TrimSpace(p.Records[0].Text) != "" {
		return "", errors.New("проверьте Document/Properties: Name, Posting и RegisterRecords")
	}
	records := p.Records[0]
	var posting string
	for _, item := range records.Items {
		prefix, local, _ := strings.Cut(item.Type, ":")
		scopes := [][]xml.Attr{item.NS, records.NS, p.NS, doc.NS, o.NS}
		value := strings.TrimSpace(item.Value)
		kind, n, _ := strings.Cut(value, ".")
		if item.XMLName != (xml.Name{Space: readable, Local: "Item"}) ||
			local != "MDObjectRef" || !matchesPrefix(prefix, readable, scopes) ||
			len(item.Nested) != 0 || !identifier.MatchString(kind) || !identifier.MatchString(n) {
			return "", errors.New("неподдерживаемая ссылка RegisterRecords/Item")
		}
		if value == target {
			if posting != "" {
				return "", fmt.Errorf("повтор RegisterRecords/Item: %s", target)
			}
			posting = p.Posting[0]
		}
	}
	return posting, nil
}

// AccumulationRegister follows RegisterRecords from every declared document.
// A missing document makes a negative answer unreliable, so fail the whole query.
func AccumulationRegister(dir, name string) (AccumulationRegisterInfo, error) {
	var zero AccumulationRegisterInfo
	if !identifier.MatchString(name) {
		return zero, ErrRegisterName
	}
	path := "AccumulationRegisters/" + name + ".xml"
	var obj registerObject
	var cfg declarations
	docs := map[string]*recorderObject{}
	refs, err := verifyWithCatalogs(dir, &cfg, func(file string) any {
		if file == path {
			return &obj
		}
		if filepath.Dir(file) == "Documents" && strings.HasSuffix(file, ".xml") {
			d := new(recorderObject)
			docs[file] = d
			return d
		}
		return &struct{}{}
	})
	if err != nil {
		return zero, err
	}
	count := 0
	for _, n := range cfg.Registers {
		if n == name {
			count++
		}
	}
	if count != 1 {
		return zero, fmt.Errorf("Configuration.xml: нужно одно объявление ChildObjects/AccumulationRegister для %q, найдено %d", name, count)
	}
	if obj.XMLName.Local != "MetaDataObject" || len(obj.Registers) != 1 {
		return zero, fmt.Errorf("%q: нужен файл с одним AccumulationRegister", path)
	}
	reg := obj.Registers[0]
	if len(reg.Names) != 1 || reg.Names[0] != name ||
		len(reg.Kinds) != 1 || (reg.Kinds[0] != "Balance" && reg.Kinds[0] != "Turnovers") {
		return zero, fmt.Errorf("%q: проверьте Properties/Name и RegisterType", path)
	}
	var fields fieldScope
	for _, group := range reg.Children {
		fields.add(group.Dimensions, group.NS, reg.NS, obj.NS)
	}
	dimensionCount := len(fields.attrs)
	for _, group := range reg.Children {
		fields.add(group.Resources, group.NS, reg.NS, obj.NS)
	}
	info := AccumulationRegisterInfo{Kind: reg.Kinds[0]}
	names, err := attributeNames(path, fields.attrs)
	if err != nil {
		return zero, err
	}
	for i, a := range fields.attrs {
		kind, dst := "Dimension", &info.Dimensions
		if i >= dimensionCount {
			kind, dst = "Resource", &info.Resources
		}
		card, err := a.card(path+": "+kind+"["+names[i]+"]", refs, false)
		if err != nil {
			return zero, err
		}
		*dst = append(*dst, RegisterField{names[i], card.Parts})
	}
	seen := map[string]bool{}
	for _, n := range cfg.Documents {
		if !identifier.MatchString(n) || seen[n] {
			return zero, fmt.Errorf("Configuration.xml: неверное или повторное имя Document %q", n)
		}
		seen[n] = true
		file := "Documents/" + n + ".xml"
		posting, err := docs[file].lookup(n, "AccumulationRegister."+name)
		if err != nil {
			return zero, fmt.Errorf("%q: %w", file, err)
		}
		if posting != "" {
			info.Recorders = append(info.Recorders, Recorder{n, posting})
		}
	}
	return info, nil
}
