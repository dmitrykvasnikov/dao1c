package dump

import (
	"maps"
	"path/filepath"
	"slices"
	"strings"
)

type translation struct {
	Lang    []string `xml:"lang"`
	Content []string `xml:"content"`
}

func (t translation) isRussian() bool {
	return slices.Contains(t.Lang, "ru")
}

type inventorySelection struct {
	only     string
	other    func(string) any
	versions bool
}

// inventory joins declarations and files by exact name, retaining unmatched entries.
type inventory[T any] struct {
	only, prefix string
	other        func(string) any
	entries      map[string]*inventoryEntry[T]
	info         versionInfo
}

type inventoryEntry[T any] struct {
	declarations int
	paths        []string
	object       *T
}

func (q *inventory[T]) entry(name string) *inventoryEntry[T] {
	if q.entries[name] == nil {
		q.entries[name] = &inventoryEntry[T]{}
	}
	return q.entries[name]
}

// Called only for XML files encountered by verify.
func (q *inventory[T]) xmlTarget(rel string) any {
	file, ok := strings.CutPrefix(filepath.ToSlash(rel), q.prefix)
	name, xmlFile := strings.CutSuffix(file, ".xml")
	if !ok || !xmlFile || strings.Contains(name, "/") {
		return &struct{}{}
	}
	if q.only != "" && name != q.only {
		if q.other != nil {
			return q.other(name)
		}
		return &struct{}{}
	}
	e := q.entry(name)
	e.object = new(T)
	return e.object
}

func scanInventory[T any](dir, prefix, suffix string, names func(declarations) []string, sel inventorySelection) (*inventory[T], error) {
	only, other := sel.only, sel.other
	q := &inventory[T]{only: only, other: other, prefix: prefix, entries: make(map[string]*inventoryEntry[T])}

	var cfg declarations
	var info *versionInfo
	if sel.versions {
		info = &q.info
	}
	_, err := verify(dir, scanOptions{cfg: &cfg, info: info, xmlTarget: q.xmlTarget, onBSL: func(rel string) {
		if suffix == "" {
			return
		} // XML-only inventory.
		path := filepath.ToSlash(rel)
		rest, ok := strings.CutPrefix(strings.TrimSuffix(path, filepath.Ext(path)), q.prefix)
		name, match := strings.CutSuffix(rest, suffix)
		if ok && match && !strings.Contains(name, "/") && (only == "" || only == name) {
			e := q.entry(name)
			e.paths = append(e.paths, path)
		}
	}})
	if err != nil {
		return nil, err
	}
	for _, name := range names(cfg) {
		if other != nil || only == "" || only == name {
			q.entry(name).declarations++
		}
	}
	return q, nil
}

type ModulePresence struct {
	Name                   string
	Declarations, BSLFiles int
	HasXML, NameMatched    bool
}

func (q *inventory[T]) rows(matches func(*T, string) bool) []ModulePresence {
	rows := make([]ModulePresence, 0, len(q.entries))
	for _, name := range slices.Sorted(maps.Keys(q.entries)) {
		e := q.entries[name]
		rows = append(rows, ModulePresence{
			Name: name, Declarations: e.declarations, BSLFiles: len(e.paths),
			HasXML: e.object != nil, NameMatched: matches(e.object, name),
		})
	}
	return rows
}
