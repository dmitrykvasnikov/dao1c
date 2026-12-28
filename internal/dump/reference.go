package dump

import (
	"encoding/xml"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"
)

const currentConfig = "http://v8.1c.ru/8.1/data/enterprise/current-config"

// CatalogReference has a target only if all three sources agree.
type CatalogReference struct {
	Name, XMLPath string
	Ambiguous     bool
}

type generatedType struct {
	Name     string `xml:"name,attr"`
	Category string `xml:"category,attr"`
}

// Keep only the names and generated types of other catalogs, not their attributes.
type referenceCatalog struct {
	Names     []string        `xml:"Properties>Name"`
	Generated []generatedType `xml:"InternalInfo>GeneratedType"`
}
type referenceTarget struct {
	XMLName      xml.Name
	Catalogs     []referenceCatalog `xml:"Catalog"`
	declarations int
}
type referenceIndex struct {
	targets map[string]*referenceTarget
	counts  map[string]int
}

func (refs *referenceIndex) finish(q *inventory[catalogObject]) {
	for name, e := range q.entries {
		t := refs.targets[name]
		if t == nil {
			t = new(referenceTarget)
			refs.targets[name] = t
		}
		if o := e.object; o != nil {
			t.XMLName = o.XMLName
			for _, c := range o.Catalogs {
				t.Catalogs = append(t.Catalogs, referenceCatalog{Names: c.Names, Generated: c.Generated})
			}
		}
		t.declarations = e.declarations
	}
	refs.countTypes()
}

func (refs *referenceIndex) countTypes() {
	refs.counts = make(map[string]int)
	for _, t := range refs.targets {
		for _, c := range t.Catalogs {
			for _, g := range c.Generated {
				if g.Category == "Ref" {
					refs.counts[g.Name]++
				}
			}
		}
	}
}

func (refs *referenceIndex) target(name string) any {
	t := new(referenceTarget)
	refs.targets[name] = t
	return t
}

// encoding/xml expands element names but not QNames in text. The innermost
// declaration wins, including a local rebinding on the Type element itself.
func matchesPrefix(prefix, uri string, scopes [][]xml.Attr) bool {
	for _, attrs := range scopes {
		found := false
		for _, a := range attrs {
			if a.Name.Space == "xmlns" && a.Name.Local == prefix {
				if found || a.Value != uri {
					return false
				}
				found = true
			}
		}
		if found {
			return true
		}
	}
	return false
}

func (refs *referenceIndex) resolve(value string, scopes [][]xml.Attr) *CatalogReference {
	prefix, local, ok := strings.Cut(strings.TrimSpace(value), ":")
	name, ref := strings.CutPrefix(local, "CatalogRef.")
	if !ok || !ref || prefix == "" || !identifier.MatchString(name) || !matchesPrefix(prefix, currentConfig, scopes) {
		return nil
	}
	return refs.catalog(name)
}

func (refs *referenceIndex) catalog(name string) *CatalogReference {
	local := "CatalogRef." + name
	result := new(CatalogReference)
	t := refs.targets[name]
	if t == nil {
		return result
	}
	if refs.counts[local] > 1 || t.declarations > 1 || len(t.Catalogs) > 1 {
		result.Ambiguous = true
		return result
	}
	if t.declarations != 1 || t.XMLName.Local != "MetaDataObject" || len(t.Catalogs) != 1 {
		return result
	}
	c := t.Catalogs[0]
	matched := false
	for _, g := range c.Generated {
		if g.Category == "Ref" && g.Name == local {
			matched = true
		}
	}
	if len(c.Names) > 1 {
		result.Ambiguous = true
		return result
	}
	if len(c.Names) == 1 && c.Names[0] == name && matched {
		result.Name = name
		result.XMLPath = "Catalogs/" + name + ".xml"
	}
	return result
}

// CatalogLink is one recognized CatalogRef occurrence, even if unresolved.
type CatalogLink struct {
	Attribute, Type string
	Target          CatalogReference
}

// CatalogRefs checks all direct attribute cards against a single snapshot index.
func CatalogRefs(dir, catalog string) ([]CatalogLink, error) {
	set, err := loadAttributes(dir, catalog)
	if err != nil {
		return nil, err
	}
	return set.links()
}

func (set attributeSet) links() ([]CatalogLink, error) {
	var links []CatalogLink
	for i, name := range set.names {
		card, err := set.card(i)
		if err != nil {
			return nil, err
		}
		for _, part := range card.Parts {
			if part.Reference != nil {
				links = append(links, CatalogLink{Attribute: name, Type: part.Value, Target: *part.Reference})
			}
		}
	}
	return links, nil
}

type CatalogBackref struct {
	Source, Attribute, Type string
}

// CatalogBackrefs validates the target and every potential source before
// returning confirmed links in catalog name order, then XML order.
func CatalogBackrefs(dir, target string) ([]CatalogBackref, error) {
	if !identifier.MatchString(target) {
		return nil, ErrCatalogName
	}
	q, err := scanCatalogs(dir, inventorySelection{versions: true})
	if err != nil {
		return nil, err
	}
	versions := catalogVersions(q)
	dest, err := catalogCard(q, target, versions[target])
	if err != nil {
		return nil, err
	}
	refs := &referenceIndex{targets: make(map[string]*referenceTarget)}
	refs.finish(q)
	ref := refs.catalog(target)
	if ref.Ambiguous {
		return nil, fmt.Errorf("%q: неоднозначный тип CatalogRef.%s", dest.XMLPath, target)
	}
	if ref.Name == "" {
		return nil, fmt.Errorf("%q: не подтверждён тип CatalogRef.%s", dest.XMLPath, target)
	}
	var rows []CatalogBackref
	for _, name := range slices.Sorted(maps.Keys(q.entries)) {
		if !identifier.MatchString(name) {
			return nil, fmt.Errorf("снимок: неверное имя справочника %q", name)
		}
		source := dest
		if name != target {
			source, err = catalogCard(q, name, versions[name])
			if err != nil {
				return nil, err
			}
		}
		set, err := source.attributeSet(refs)
		if err != nil {
			return nil, err
		}
		links, err := set.links()
		if err != nil {
			return nil, err
		}
		for _, link := range links {
			if link.Target.Name == target {
				rows = append(rows, CatalogBackref{Source: name, Attribute: link.Attribute, Type: link.Type})
			}
		}
	}
	return rows, nil
}

// Group only top-level records for known catalogs. Keep XML order and leave
// validation to match so errors still follow card order, not Metadata order.
func catalogVersions(q *inventory[catalogObject]) map[string]versionRecords {
	byName := make(map[string]versionRecords, len(q.entries))
	records := q.info.Versions
	for i := range records {
		name, ok := strings.CutPrefix(records[i].Name, "Catalog.")
		if !ok || q.entries[name] == nil {
			continue
		}
		if prev := byName[name]; prev != nil {
			byName[name] = append(prev, records[i])
		} else {
			// Cap the slice so appending a duplicate cannot overwrite its neighbor.
			byName[name] = records[i : i+1 : i+1]
		}
	}
	return byName
}

func verifyWithCatalogs(dir string, cfg *declarations, target func(string) any) (*referenceIndex, error) {
	refs := &referenceIndex{targets: make(map[string]*referenceTarget)}
	_, err := verify(dir, scanOptions{cfg: cfg, xmlTarget: func(rel string) any {
		file := filepath.ToSlash(rel)
		if filepath.Dir(file) == "Catalogs" && strings.HasSuffix(file, ".xml") {
			return refs.target(strings.TrimSuffix(filepath.Base(file), ".xml"))
		}
		return target(file)
	}})
	if err != nil {
		return nil, err
	}
	for _, n := range cfg.Catalogs {
		if t := refs.targets[n]; t != nil {
			t.declarations++
		} else {
			refs.targets[n] = &referenceTarget{declarations: 1}
		}
	}
	refs.countTypes()
	return refs, nil
}
