package dump

import (
	"encoding/xml"
	"errors"
	"fmt"
	"regexp"
)

var ErrModuleName = errors.New("укажите имя общего модуля, а не путь")
var identifier = regexp.MustCompile(`^[\pL_][\pL\p{Nd}_]*$`)
var uuid = regexp.MustCompile(`^[[:xdigit:]]{8}(-[[:xdigit:]]{4}){3}-[[:xdigit:]]{12}$`)

type ModuleInfo struct {
	Name, Synonym, UUID, Path                                                       string
	Server, ClientManagedApplication, ClientOrdinaryApplication, ExternalConnection bool
	Global, ServerCall, Privileged                                                  bool
	VersionMatched                                                                  bool
}

type moduleObject struct {
	XMLName xml.Name
	Modules []struct {
		UUID       string `xml:"uuid,attr"`
		Properties struct {
			Name                                                                            []string
			Synonyms                                                                        []translation `xml:"Synonym>item"`
			Server, ClientManagedApplication, ClientOrdinaryApplication, ExternalConnection []string
			Global, ServerCall, Privileged                                                  []string
		}
	} `xml:"CommonModule"`
}

func scanCommonModules(dir, only string) (*inventory[moduleObject], error) {
	return scanInventory[moduleObject](dir, "CommonModules/", "/Ext/Module", func(cfg declarations) []string { return cfg.Modules }, inventorySelection{only: only, versions: only != ""})
}

func (o *moduleObject) single() bool {
	return o != nil && o.XMLName.Local == "MetaDataObject" && len(o.Modules) == 1
}

func (o *moduleObject) matches(name string) bool {
	if !o.single() {
		return false
	}
	names := o.Modules[0].Properties.Name
	return len(names) == 1 && names[0] == name
}

// CommonModules reports presence, not completeness or validity of a module card.
func CommonModules(dir string) ([]ModulePresence, error) {
	q, err := scanCommonModules(dir, "")
	if err != nil {
		return nil, err
	}
	return q.rows((*moduleObject).matches), nil
}

// CommonModule matches paths from WalkDir only. Neither XML nor name supplies a path to open.
func CommonModule(dir, name string) (ModuleInfo, error) {
	if !identifier.MatchString(name) {
		return ModuleInfo{}, ErrModuleName
	}
	q, err := scanCommonModules(dir, name)
	if err != nil {
		return ModuleInfo{}, err
	}
	e := q.entry(name)
	count := e.declarations
	paths := e.paths
	xmlPath := "CommonModules/" + name + ".xml"
	if count != 1 {
		return ModuleInfo{}, fmt.Errorf("Configuration.xml: найдено записей ChildObjects/CommonModule для %q: %d, нужна одна", name, count)
	}
	if !e.object.single() {
		return ModuleInfo{}, fmt.Errorf("%q: нужен файл с одним CommonModule", xmlPath)
	}
	obj := e.object.Modules[0]
	p := obj.Properties
	if !e.object.matches(name) {
		return ModuleInfo{}, fmt.Errorf("%q: требуется один Name, совпадающий с именем модуля", xmlPath)
	}
	matched, err := q.info.Versions.match(xmlPath, "CommonModule."+name, obj.UUID)
	if err != nil {
		return ModuleInfo{}, err
	}
	m := ModuleInfo{Name: name, UUID: obj.UUID, VersionMatched: matched != nil}
	for _, item := range p.Synonyms {
		// Keep the first Russian item and the last scalar values, as before.
		if len(item.Lang) > 0 && item.Lang[len(item.Lang)-1] == "ru" {
			if len(item.Content) > 0 {
				m.Synonym = item.Content[len(item.Content)-1]
			}
			break
		}
	}
	for _, flag := range []struct {
		name   string
		values []string
		dest   *bool
	}{
		{"Server", p.Server, &m.Server},
		{"ClientManagedApplication", p.ClientManagedApplication, &m.ClientManagedApplication},
		{"ClientOrdinaryApplication", p.ClientOrdinaryApplication, &m.ClientOrdinaryApplication},
		{"ExternalConnection", p.ExternalConnection, &m.ExternalConnection},
		{"Global", p.Global, &m.Global},
		{"ServerCall", p.ServerCall, &m.ServerCall},
		{"Privileged", p.Privileged, &m.Privileged},
	} {
		if len(flag.values) != 1 || (flag.values[0] != "true" && flag.values[0] != "false") {
			return ModuleInfo{}, fmt.Errorf("%q: требуется одно свойство %s со значением true или false", xmlPath, flag.name)
		}
		*flag.dest = flag.values[0] == "true"
	}
	if len(paths) != 1 {
		return ModuleInfo{}, fmt.Errorf("CommonModules/%s/Ext/Module.bsl: найдено файлов: %d, нужен один", name, len(paths))
	}
	m.Path = paths[0]
	return m, nil
}
