package dump

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	moduleID  = "11111111-2222-3333-4444-555555555555"
	moduleXML = "CommonModules/Пример.xml"
	moduleBSL = "CommonModules/Пример/Ext/Module.BsL"
	child     = `<CommonModule>Пример</CommonModule>`
	version   = `<Metadata name="CommonModule.Пример" id="` + moduleID + `"/>`
)

func moduleSample(t *testing.T) string {
	t.Helper()
	dir := sample(t)
	put(t, dir, "ConfigDumpInfo.xml", `<ConfigDumpInfo format="Hierarchical"><ConfigVersions>`+version+`<Metadata name="CommonModule.Пример.Module" id="other"/></ConfigVersions></ConfigDumpInfo>`)
	put(t, dir, "Configuration.xml", `<MetaDataObject><Configuration><Properties><DefaultLanguage>Language.Русский</DefaultLanguage></Properties><ChildObjects>`+child+`</ChildObjects></Configuration></MetaDataObject>`)
	put(t, dir, moduleXML, `<MetaDataObject xmlns="urn:test" xmlns:v8="urn:v8"><CommonModule uuid="`+moduleID+`"><Properties>
 <Name>Пример</Name><Synonym><v8:item><v8:lang>ru</v8:lang><v8:content>Мой пример</v8:content></v8:item></Synonym>
 <Server>true</Server><ClientManagedApplication>false</ClientManagedApplication><ClientOrdinaryApplication>true</ClientOrdinaryApplication><ExternalConnection>false</ExternalConnection>
 <Global>false</Global><ServerCall>true</ServerCall><Privileged>false</Privileged>
 </Properties></CommonModule></MetaDataObject>`)
	put(t, dir, moduleBSL, "")
	return dir
}

func TestCommonModule(t *testing.T) {
	dir := moduleSample(t)
	want := ModuleInfo{Name: "Пример", Synonym: "Мой пример", UUID: moduleID, Path: moduleBSL, Server: true, ClientOrdinaryApplication: true, ServerCall: true, VersionMatched: true}
	for _, matched := range []bool{true, false} {
		if !matched {
			put(t, dir, "ConfigDumpInfo.xml", `<ConfigDumpInfo format="Hierarchical"><ConfigVersions/></ConfigDumpInfo>`)
		}
		want.VersionMatched = matched
		if got, err := CommonModule(dir, "Пример"); err != nil || got != want {
			t.Fatal(got, err)
		}
	}
}

func TestCommonModuleErrors(t *testing.T) {
	for _, tc := range []struct{ file, from, to, want string }{
		{"Configuration.xml", child, "", "ChildObjects"},
		{"Configuration.xml", child, child + child, "ChildObjects"},
		{"Configuration.xml", "Language.Русский", "Language.Other", "Languages"},
		{"ConfigDumpInfo.xml", "Hierarchical", "Plain", "Hierarchical"},
		{"ConfigDumpInfo.xml", moduleID, "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee", "UUID"},
		{"ConfigDumpInfo.xml", version, version + version, "ConfigVersions"},
		{moduleXML, "<Name>", "<Name>Other</Name><Name>", "Name"},
		{moduleXML, "Пример", "../Other", "Name"},
		{moduleXML, moduleID, "", "UUID"},
		{moduleXML, "<Server>true</Server>", "", "Server"},
		{moduleXML, "<Global>false</Global>", "<Global>no</Global>", "Global"},
		{moduleXML, "<ServerCall>true</ServerCall>", "<ServerCall>true</ServerCall><ServerCall>false</ServerCall>", "ServerCall"},
		{moduleXML, "", "", moduleXML},
		{moduleBSL, "", "", "Module.bsl"},
	} {
		t.Run(tc.want, func(t *testing.T) {
			dir := moduleSample(t)
			path := filepath.Join(dir, tc.file)
			if tc.from == "" {
				if err := os.Remove(path); err != nil {
					t.Fatal(err)
				}
			} else {
				data, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				if !strings.Contains(string(data), tc.from) {
					t.Fatal(tc.from)
				}
				put(t, dir, tc.file, strings.Replace(string(data), tc.from, tc.to, 1))
			}
			if got, err := CommonModule(dir, "Пример"); err == nil || !strings.Contains(err.Error(), tc.want) || got != (ModuleInfo{}) {
				t.Fatal(got, err)
			}
		})
	}
}

func TestCommonModules(t *testing.T) {
	dir := moduleSample(t)
	put(t, dir, "Configuration.xml", `<MetaDataObject><Configuration><Properties><DefaultLanguage>Language.Русский</DefaultLanguage></Properties><ChildObjects>`+child+`<CommonModule>B</CommonModule><CommonModule>A</CommonModule><CommonModule>A</CommonModule></ChildObjects></Configuration></MetaDataObject>`)
	put(t, dir, "CommonModules/B.xml", `<MetaDataObject><CommonModule><Properties><Name>B</Name></Properties></CommonModule></MetaDataObject>`)
	put(t, dir, "CommonModules/C.xml", `<MetaDataObject><CommonModule><Properties><Name>B</Name></Properties></CommonModule></MetaDataObject>`)
	put(t, dir, "CommonModules/D/Ext/Module.BSL", "")
	put(t, dir, "CommonModules/D/Ext/Other.bsl", "")
	put(t, dir, "CommonModules/D/Ext/Other.xml", "<Other/>")
	put(t, dir, "Documents/X/Ext/Module.bsl", "")
	want := []ModulePresence{
		{Name: "A", Declarations: 2},
		{Name: "B", Declarations: 1, HasXML: true, NameMatched: true},
		{Name: "C", HasXML: true},
		{Name: "D", BSLFiles: 1},
		{Name: "Пример", Declarations: 1, HasXML: true, NameMatched: true, BSLFiles: 1},
	}
	if got, err := CommonModules(dir); err != nil || !slices.Equal(got, want) {
		t.Fatal(got, err)
	}
	if _, err := CommonModule(dir, "Пример"); err != nil {
		t.Fatal(err)
	}
	put(t, dir, "Я.xml", "<broken>")
	if got, err := CommonModules(dir); err == nil || got != nil {
		t.Fatal(got, err)
	}
}
