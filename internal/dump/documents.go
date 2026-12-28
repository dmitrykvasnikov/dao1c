package dump

import "encoding/xml"

type documentHeaderXML struct {
	XMLName   xml.Name
	Documents []documentHeader `xml:"Document"`
}

type documentHeader struct {
	ID        string        `xml:"uuid,attr"`
	Names     []string      `xml:"Properties>Name"`
	Synonyms  []translation `xml:"Properties>Synonym>item"`
	Belonging []string      `xml:"Properties>ObjectBelonging"`
	Targets   []string      `xml:"Properties>ExtendedConfigurationObject"`
}

func scanDocuments(dir, name string) (*inventory[documentHeaderXML], error) {
	return scanInventory[documentHeaderXML](dir, "Documents/", "/Ext/ObjectModule", func(c declarations) []string { return c.Documents }, inventorySelection{only: name})
}

func (o *documentHeaderXML) matches(name string) bool {
	if o == nil || o.XMLName.Local != "MetaDataObject" || len(o.Documents) != 1 || !identifier.MatchString(name) {
		return false
	}
	names := o.Documents[0].Names
	return len(names) == 1 && names[0] == name
}

type DocumentPresence struct {
	ModulePresence
	XMLPath string
	Synonym *string
}

func (d DocumentPresence) Confirmed() bool {
	return d.Declarations == 1 && d.NameMatched
}

// Documents reads Russian labels only for unambiguous declarations and matching files.
func Documents(dir string) ([]DocumentPresence, error) {
	q, err := scanDocuments(dir, "")
	if err != nil {
		return nil, err
	}
	rows := q.rows((*documentHeaderXML).matches)
	result := make([]DocumentPresence, 0, len(rows))
	for _, r := range rows {
		d := DocumentPresence{ModulePresence: r}
		if r.HasXML {
			d.XMLPath = "Documents/" + r.Name + ".xml"
		}
		if d.Confirmed() {
			obj := q.entries[r.Name].object.Documents[0]
			d.Synonym, err = russianSynonym(d.XMLPath, obj.Synonyms)
			if err != nil {
				return nil, err
			}
		}
		result = append(result, d)
	}
	return result, nil
}
