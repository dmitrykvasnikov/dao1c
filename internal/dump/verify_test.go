package dump

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func put(t testing.TB, dir, name, data string) {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
}

func sample(t testing.TB) string {
	t.Helper()
	dir := t.TempDir()
	put(t, dir, "ConfigDumpInfo.xml", `<ConfigDumpInfo format="Hierarchical"><ConfigVersions/></ConfigDumpInfo>`)
	put(t, dir, "Configuration.xml", "\ufeff"+`<MetaDataObject xmlns="urn:test"><Configuration><Properties><DefaultLanguage>Language.Русский</DefaultLanguage></Properties></Configuration></MetaDataObject>`)
	put(t, dir, "Languages/Русский.xml", `<MetaDataObject><Language><Properties><Name>Русский</Name><LanguageCode>ru</LanguageCode></Properties></Language></MetaDataObject>`)
	return dir
}

func TestSample(t *testing.T) {
	dir := sample(t)
	if got, err := Verify(dir); err != nil || got != (Summary{XMLCount: 3, LanguageCode: "ru"}) {
		t.Fatal(got, err)
	}
	put(t, dir, "Languages/English.xml", `<MetaDataObject><Language><Properties><Name>English</Name><LanguageCode>en</LanguageCode></Properties></Language></MetaDataObject>`)
	put(t, dir, "Configuration.xml", `<MetaDataObject><Configuration><Properties><DefaultLanguage>Language.English</DefaultLanguage></Properties></Configuration></MetaDataObject>`)
	put(t, dir, "Documents/Example/Ext/Form.XML", `<Form/>`)
	put(t, dir, "Documents/Example/Ext/Module.bsl", `<`)
	if got, err := Verify(dir); err != nil || got != (Summary{XMLCount: 5, LanguageCode: "en"}) {
		t.Fatal(got, err)
	}
}

func TestInvalid(t *testing.T) {
	for _, name := range []string{"ConfigDumpInfo.xml", "Configuration.xml", "Languages/Русский.xml"} {
		t.Run("missing/"+name, func(t *testing.T) {
			dir := sample(t)
			if err := os.Remove(filepath.Join(dir, name)); err != nil {
				t.Fatal(err)
			}
			if _, err := Verify(dir); err == nil {
				t.Fatal("accepted missing file")
			}
		})
	}
	for _, tc := range []struct{ name, data, want string }{
		{"ConfigDumpInfo.xml", `<ConfigDumpInfo format="Plain"/>`, "Hierarchical"},
		{"Configuration.xml", `<MetaDataObject/>`, "DefaultLanguage"},
		{"Configuration.xml", `<MetaDataObject><Configuration><Properties><DefaultLanguage>Language.English</DefaultLanguage></Properties></Configuration></MetaDataObject>`, "Languages"},
		{"Languages/Русский.xml", `<MetaDataObject><Language><Properties><Name>Other</Name><LanguageCode>ru</LanguageCode></Properties></Language></MetaDataObject>`, "Name"},
		{"Languages/Русский.xml", `<MetaDataObject><Language><Properties><Name>Русский</Name><LanguageCode> </LanguageCode></Properties></Language></MetaDataObject>`, "LanguageCode"},
		{"Documents/Example.xml", `<Object><Item></Object>`, "Example.xml"},
		{"Forms/Bad.XML", `<Form/><Form/>`, "Bad.XML"},
		{"Empty.xml", "", "Empty.xml"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := sample(t)
			put(t, dir, tc.name, tc.data)
			if _, err := Verify(dir); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatal(err)
			}
		})
	}
}

func TestRejectLink(t *testing.T) {
	dir := sample(t)
	if err := os.Symlink(filepath.Join(dir, "Configuration.xml"), filepath.Join(dir, "link.xml")); err != nil {
		t.Skip(err)
	}
	if _, err := Verify(dir); err == nil {
		t.Fatal("accepted symlink")
	}
}

func TestModules(t *testing.T) {
	dir := sample(t)
	put(t, dir, "A/Ext/Модуль.BsL", "<")
	put(t, dir, "A.bsl", "")
	put(t, dir, "A/Ext/Модуль.bsl.bak", "")
	put(t, dir, "Documents/Пример/Ext/ObjectModule.bsl", "")
	paths, err := Modules(dir)
	if err != nil || strings.Join(paths, "\n") != "A.bsl\nA/Ext/Модуль.BsL\nDocuments/Пример/Ext/ObjectModule.bsl" {
		t.Fatal(paths, err)
	}
	put(t, dir, "Z.xml", "<")
	if paths, err := Modules(dir); err == nil || paths != nil {
		t.Fatal(paths, err)
	}
}

func TestModulesRejectLink(t *testing.T) {
	dir := sample(t)
	put(t, dir, "A.bsl", "")
	if err := os.Symlink(filepath.Join(dir, "A.bsl"), filepath.Join(dir, "Z.bsl")); err != nil {
		t.Skip(err)
	}
	if paths, err := Modules(dir); err == nil || paths != nil {
		t.Fatal(paths, err)
	}
}
