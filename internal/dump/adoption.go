package dump

import (
	"errors"
	"fmt"
	"strings"
)

var ErrAdoption = errors.New("укажите каталог основной конфигурации, каталог расширения и имя документа")

type Adoption struct {
	XMLPath, ModulePath           string
	BaseID, ExtensionID, TargetID string
	BaseModule, ExtensionModule   bool
}

// DocumentAdoption checks an explicit same-name pair, not the applicability of a CFE.
func DocumentAdoption(base, extension, name string) (Adoption, error) {
	if !identifier.MatchString(name) || strings.TrimSpace(extension) == "" || strings.HasPrefix(extension, "-") {
		return Adoption{}, ErrAdoption
	}
	a := Adoption{XMLPath: "Documents/" + name + ".xml", ModulePath: "Documents/" + name + "/Ext/ObjectModule.bsl"}
	b, baseModule, err := readAdoptionDocument(base, name, a)
	if err != nil {
		return Adoption{}, fmt.Errorf("основная конфигурация: %w", err)
	}
	if len(b.Targets) != 0 || len(b.Belonging) != 0 {
		return Adoption{}, fmt.Errorf("%q: ожидался основной документ без свойств расширения", a.XMLPath)
	}
	d, extensionModule, err := readAdoptionDocument(extension, name, a)
	if err != nil {
		return Adoption{}, fmt.Errorf("расширение: %w", err)
	}
	a.BaseID, a.BaseModule = b.ID, baseModule
	if len(d.Belonging) != 1 || d.Belonging[0] != "Adopted" || len(d.Targets) != 1 || !uuid.MatchString(d.Targets[0]) {
		return Adoption{}, fmt.Errorf("расширение: %q: нужны ObjectBelonging=Adopted и ExtendedConfigurationObject с UUID", a.XMLPath)
	}
	a.ExtensionID, a.ExtensionModule, a.TargetID = d.ID, extensionModule, d.Targets[0]
	if !strings.EqualFold(a.BaseID, a.TargetID) || strings.EqualFold(a.BaseID, a.ExtensionID) {
		return Adoption{}, fmt.Errorf("%q: не подтверждено заимствование: UUID основы %s, расширения %s, ExtendedConfigurationObject %s", a.XMLPath, a.BaseID, a.ExtensionID, a.TargetID)
	}
	return a, nil
}

func readAdoptionDocument(dir, name string, a Adoption) (documentHeader, bool, error) {
	q, err := scanDocuments(dir, name)
	if err != nil {
		return documentHeader{}, false, err
	}
	e := q.entries[name]
	if e == nil || e.declarations != 1 || e.object == nil || e.object.XMLName.Local != "MetaDataObject" || len(e.object.Documents) != 1 {
		return documentHeader{}, false, fmt.Errorf("%q: нужны одна декларация Document и один объект", a.XMLPath)
	}
	d := e.object.Documents[0]
	if len(d.Names) != 1 || d.Names[0] != name || !uuid.MatchString(d.ID) {
		return documentHeader{}, false, fmt.Errorf("%q: проверьте Properties/Name и UUID", a.XMLPath)
	}
	present := len(e.paths) == 1 && e.paths[0] == a.ModulePath
	return d, present, nil
}
