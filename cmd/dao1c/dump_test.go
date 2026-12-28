package main

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dmitrykvasnikov/dao1c/internal/dump"
	"github.com/dmitrykvasnikov/dao1c/internal/infobase"
	"github.com/dmitrykvasnikov/dao1c/internal/launch"
	"github.com/dmitrykvasnikov/dao1c/internal/platform"
)

func TestDump(t *testing.T) {
	root, base := t.TempDir(), t.TempDir()
	for _, args := range [][]string{{"check", "1", "--out-root", root}, {"dump", "1", "--dry-run", "--out-root", root}, {"dump", "1", "--out-root", "relative"}, {"dump", "1", "--out-root", root, "--out-root", root}} {
		if !errors.Is(runBase(io.Discard, args), errLaunchUsage) {
			t.Fatal(args)
		}
	}
	write := func(path, text string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(base, "1Cv8.1CD"), "")
	git := t.TempDir()
	write(filepath.Join(git, ".git"), "")
	file := infobase.Entry{Name: "A", File: base}
	server := infobase.Entry{Name: "A", Server: "example", Ref: "dev"}
	for _, tc := range []struct {
		name         string
		e            infobase.Entry
		root, answer string
		call, ok     bool
	}{
		{"server", server, root, "A", false, false}, {"cancel", file, root, "B", false, false}, {"repo", file, git, "A", false, false}, {"source", file, base, "A", false, false},
		{"process", file, root, "A", true, false}, {"journal", file, root, "A", true, false}, {"missing", file, root, "A", true, false}, {"broken", file, root, "A", true, false}, {"language", file, root, "A", true, true}, {"format", file, root, "A", true, false}, {"success", file, root, "A", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, err := launch.Build("dump", tc.e, []platform.Candidate{{Executables: []string{"1cv8"}}}, 1)
			if err != nil {
				t.Fatal(err)
			}
			called := false
			err = executePlan(strings.NewReader(tc.answer), io.Discard, tc.e, p, tc.root, func(_ string, args ...string) error {
				called = true
				dest, log := args[5], args[9]
				entries, err := os.ReadDir(dest)
				if err != nil || len(entries) != 0 || filepath.Dir(dest) != filepath.Dir(log) || filepath.Dir(filepath.Dir(dest)) != root {
					t.Fatal(args)
				}
				journal, format, name, code := "\ufeff", "Hierarchical", "Русский", "ru"
				switch tc.name {
				case "journal":
					journal = "other"
				case "language":
					name, code = "English", "en"
				case "format":
					format = "Plain"
				}
				write(log, journal)
				write(filepath.Join(dest, "ConfigDumpInfo.xml"), `<ConfigDumpInfo format="`+format+`"/>`)
				cfg := `<MetaDataObject><Configuration><Properties><DefaultLanguage>Language.` + name + `</DefaultLanguage></Properties></Configuration></MetaDataObject>`
				if tc.name == "broken" {
					cfg += "<x/>"
				}
				write(filepath.Join(dest, "Configuration.xml"), cfg)
				if tc.name != "missing" {
					if err := os.Mkdir(filepath.Join(dest, "Languages"), 0700); err != nil {
						t.Fatal(err)
					}
					write(filepath.Join(dest, "Languages", name+".xml"), `<MetaDataObject><Language><Properties><Name>`+name+`</Name><LanguageCode>`+code+`</LanguageCode></Properties></Language></MetaDataObject>`)
				}
				if tc.name == "process" {
					return errors.New("failed")
				}
				return nil
			})
			if called != tc.call || (err == nil) != tc.ok {
				t.Fatal(called, err)
			}
		})
	}
}

func cliSnapshot(t *testing.T) string {
	t.Helper()
	t.Setenv("HOME", "")
	t.Chdir(t.TempDir())
	const dir = "снимок XML"
	if err := os.MkdirAll(filepath.Join(dir, "Languages"), 0700); err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string]string{
		"ConfigDumpInfo.xml":    `<ConfigDumpInfo format="Hierarchical"/>`,
		"Configuration.xml":     `<MetaDataObject><Configuration><Properties><DefaultLanguage>Language.English</DefaultLanguage></Properties></Configuration></MetaDataObject>`,
		"Languages/English.xml": `<MetaDataObject><Language><Properties><Name>English</Name><LanguageCode>en</LanguageCode></Properties></Language></MetaDataObject>`,
		"Other.XML":             `<Extra/>`,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestDumpVerifyCLI(t *testing.T) {
	dir := cliSnapshot(t)
	var out, stderr strings.Builder
	args := []string{"dump", "verify", dir}
	if code := runCLI(args, &out, &stderr); code != 0 || stderr.Len() != 0 || out.String() != "Hierarchical: разобрано XML: 4. Код языка по умолчанию: \"en\". Полнота конфигурации не проверялась.\n" {
		t.Fatal(code, out.String(), stderr.String())
	}
	if err := os.WriteFile(filepath.Join(dir, "Other.XML"), []byte("<"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		args []string
		code int
		want string
	}{
		{args, 1, "Other.XML"},
		{[]string{"dump", "verify", "missing"}, 1, "missing"},
		{args[:1], 2, "dump verify"},
		{args[:2], 2, "dump verify"},
		{[]string{"dump", "info", dir}, 2, "dump verify"},
		{[]string{"dump", "verify", ""}, 2, "dump verify"},
		{[]string{"dump", "verify", "--dry-run"}, 2, "dump verify"},
		{[]string{"dump", "verify", dir, "extra"}, 2, "dump verify"},
	} {
		out.Reset()
		stderr.Reset()
		if code := runCLI(tc.args, &out, &stderr); code != tc.code || out.Len() != 0 || !strings.Contains(stderr.String(), tc.want) {
			t.Errorf("%q: %d %q %q", tc.args, code, out.String(), stderr.String())
		}
	}
}

func TestDumpModulesCLI(t *testing.T) {
	dir := cliSnapshot(t)
	args := []string{"dump", "modules", dir}
	check := func(args []string, code int, want, diagnostic string) {
		t.Helper()
		var out, stderr strings.Builder
		got := runCLI(args, &out, &stderr)
		if got != code || out.String() != want || !strings.Contains(stderr.String(), diagnostic) || (code == 0 && stderr.Len() != 0) {
			t.Fatalf("%q: %d %q %q", args, got, out.String(), stderr.String())
		}
	}
	check(args[:2], 2, "", "dump modules")
	check([]string{"dump", "modules", "--dry-run"}, 2, "", "dump modules")
	check([]string{"dump", "modules", dir, "extra"}, 2, "", "dump modules")
	check(args, 0, "Файлы BSL не найдены.\n", "")
	for _, name := range []string{"Б.BSL", "A.bsl"} {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	check(args, 0, "A.bsl\nБ.BSL\n", "")
	if err := os.WriteFile(filepath.Join(dir, "Я.xml"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	check(args, 1, "", "Я.xml")
}

func TestModuleInfoCLI(t *testing.T) {
	dir := cliSnapshot(t)
	args := []string{"dump", "module-info", dir, "Demo"}
	for _, bad := range [][]string{args[:3], append(args, "extra"), {"dump", "module-info", dir, "../Demo"}, {"dump", "module-info", dir, `X\Demo`}, {"dump", "module-info", dir, ""}} {
		if code := runCLI(bad, io.Discard, io.Discard); code != 2 {
			t.Fatal(bad, code)
		}
	}
	var out, stderr strings.Builder
	if code := runCLI(args, &out, &stderr); code != 1 || out.Len() != 0 || !strings.Contains(stderr.String(), "ChildObjects") {
		t.Fatal(code, out.String(), stderr.String())
	}
	writeDemo(t, dir, "not displayed")
	stderr.Reset()
	if code := runCLI(args, &out, &stderr); code != 0 || stderr.Len() != 0 || strings.Contains(out.String(), "not displayed") {
		t.Fatal(code, out.String(), stderr.String())
	}
	for _, want := range []string{"Общий модуль: Demo", "UUID не сверён", "Сервер: Да", "Вызов сервера: Нет", "CommonModules/Demo/Ext/Module.bsl"} {
		if !strings.Contains(out.String(), want) {
			t.Fatal(out.String())
		}
	}
}

func TestCommonModulesCLI(t *testing.T) {
	dir := cliSnapshot(t)
	args := []string{"dump", "common-modules", dir}
	for _, bad := range [][]string{args[:2], append(args, "extra"), {"dump", "common-modules", "--dry-run"}} {
		if code := runCLI(bad, io.Discard, io.Discard); code != 2 {
			t.Fatal(bad, code)
		}
	}
	var out, stderr strings.Builder
	if code := runCLI(args, &out, &stderr); code != 0 || out.String() != "Общие модули не найдены.\n" || stderr.Len() != 0 {
		t.Fatal(code, out.String(), stderr.String())
	}
	if err := os.Mkdir(filepath.Join(dir, "CommonModules"), 0700); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "CommonModules", "Extra.xml")
	if err := os.WriteFile(file, []byte("<Other/>"), 0600); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runCLI(args, &out, &stderr); code != 0 || strings.Join(strings.Fields(out.String()), " ") != "Имя Объявлений XML Файлов BSL Extra 0 имя не подтверждено 0" || stderr.Len() != 0 {
		t.Fatal(code, out.String(), stderr.String())
	}
	if err := os.WriteFile(file, nil, 0600); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runCLI(args, &out, &stderr); code != 1 || out.Len() != 0 || !strings.Contains(stderr.String(), "Extra.xml") {
		t.Fatal(code, out.String(), stderr.String())
	}
}

func writeDemo(t *testing.T, dir, source string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(dir, "CommonModules/Demo/Ext"), 0700); err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string]string{
		"Configuration.xml":                 `<MetaDataObject><Configuration><Properties><DefaultLanguage>Language.English</DefaultLanguage></Properties><ChildObjects><CommonModule>Demo</CommonModule></ChildObjects></Configuration></MetaDataObject>`,
		"CommonModules/Demo.xml":            `<MetaDataObject><CommonModule uuid="11111111-2222-3333-4444-555555555555"><Properties><Name>Demo</Name><Server>true</Server><Global>false</Global><ServerCall>false</ServerCall><Privileged>false</Privileged><ClientManagedApplication>false</ClientManagedApplication><ClientOrdinaryApplication>false</ClientOrdinaryApplication><ExternalConnection>false</ExternalConnection></Properties></CommonModule></MetaDataObject>`,
		"CommonModules/Demo/Ext/Module.bsl": source,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestModuleSourceCLI(t *testing.T) {
	dir := cliSnapshot(t)
	writeDemo(t, dir, "skip\n\tСообщить(\"Да\");\x1b\n\nend")
	check := func(code int, want string, params ...string) {
		t.Helper()
		var out, stderr strings.Builder
		got := runCLI(append([]string{"dump", "module-source", dir}, params...), &out, &stderr)
		if got != code || out.String() != want || (stderr.Len() == 0) != (code == 0) {
			t.Fatal(params, got, out.String(), stderr.String())
		}
	}
	check(0, "2: \\tСообщить(\"Да\");\\x1b\n3: \n", "Demo", "2", "3")
	check(1, "", "Demo", "1", "5")
	check(2, "", "Demo", "1")
	check(2, "", "../Demo", "1", "1")
	check(2, "", "Demo", "0", "1")
	check(2, "", "Demo", "2", "1")
	check(2, "", "Demo", "1", "101")
	check(2, "", "Demo", "1", "x")
	writeDemo(t, dir, strings.Repeat("\t", 17000))
	check(1, "", "Demo", "1", "1")
}

func TestModuleFindCLI(t *testing.T) {
	dir := cliSnapshot(t)
	check := func(code int, want string, params ...string) {
		t.Helper()
		var out, stderr strings.Builder
		got := runCLI(append([]string{"dump", "module-find", dir}, params...), &out, &stderr)
		if got != code || out.String() != want || (stderr.Len() == 0) != (code == 0) {
			t.Fatal(params, got, out.String(), stderr.String())
		}
	}
	writeDemo(t, dir, "\ufeffтекст\r\n\r\n\tСумма(А)\x1b\r\n// сумма(А)")
	check(0, "3: \\tСумма(А)\\x1b\n4: // сумма(А)\n", "Demo", "СУММА(а)")
	check(0, "Совпадений нет.\n", "Demo", ".*")
	check(2, "", "Demo", "")
	check(2, "", "Demo")
	check(2, "", "Demo", "a", "b")
	check(2, "", "../Demo", "a")
	check(1, "", "Другой", "a")
	writeDemo(t, dir, "x\n\xff")
	check(1, "", "Demo", "x")
	writeDemo(t, dir, strings.Repeat("x", 33000)+"\nx")
	check(0, "1: [строка не помещается в вывод]\nВывод ограничен. Всего строк с совпадениями: 2.\n", "Demo", "x")
}

func TestFindCLI(t *testing.T) {
	dir := cliSnapshot(t)
	check := func(code int, want string, params ...string) {
		t.Helper()
		var out, stderr strings.Builder
		got := runCLI(append([]string{"dump", "find", dir}, params...), &out, &stderr)
		if got != code || out.String() != want || (stderr.Len() == 0) != (code == 0) {
			t.Fatal(params, got, out.String(), stderr.String())
		}
	}
	check(2, "")
	check(2, "", " ")
	check(2, "", "a", "b")
	check(0, "Совпадений нет.\n", "тест")
	writeDemo(t, dir, "\n\tТест")
	put := func(path, data string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, path), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	put("Я.bsl", "тест!")
	check(0, "CommonModules/Demo/Ext/Module.bsl:2: \\tТест\nЯ.bsl:1: тест!\n", "тест")
	put("Я.bsl", strings.Repeat("тест", 5000))
	check(0, "CommonModules/Demo/Ext/Module.bsl:2: \\tТест\nЯ.bsl:1: [строка не помещается в вывод]\nВывод ограничен. Всего строк с совпадениями: 2.\n", "тест")
	put("Я.bsl", "\xff")
	check(1, "", "тест")
	put("Я.bsl", "тест")
	put("Я.xml", "<broken>")
	check(1, "", "тест")
}

func TestFindEscapesPath(t *testing.T) {
	var out strings.Builder
	hits := dump.Matches{Total: 1, Lines: []dump.SourceLine{{Path: "A/Б\nC.bsl", Number: 2, Text: "Тест"}}}
	if err := printMatches(&out, hits, true); err != nil || out.String() != `"A/Б\nC.bsl":2: Тест`+"\n" {
		t.Fatal(out.String(), err)
	}
}

func TestSourceCLI(t *testing.T) {
	dir := cliSnapshot(t)
	const path = "Файл с пробелом.BsL"
	if err := os.WriteFile(filepath.Join(dir, path), []byte("\ufeffодин\r\n\tдва\x1b\r\n\r\n"), 0600); err != nil {
		t.Fatal(err)
	}
	check := func(code int, want string, params ...string) {
		t.Helper()
		var out, stderr strings.Builder
		got := runCLI(append([]string{"dump", "source", dir}, params...), &out, &stderr)
		if got != code || out.String() != want || (stderr.Len() == 0) != (code == 0) {
			t.Fatal(params, got, out.String(), stderr.String())
		}
	}
	check(0, "2: \\tдва\\x1b\n3: \n", path, "2", "3")
	check(1, "", path, "1", "4")
	check(1, "", "missing.bsl", "1", "1")
	check(2, "", "../outside.bsl", "1", "1")
	check(2, "", path, "1")
	check(2, "", path, "0", "1")
	check(2, "", path, "1", "101")
	check(2, "", path, "2", "1")
	check(2, "", path, "1", "x")
}

func TestCatalogInfoCLI(t *testing.T) {
	dir := cliSnapshot(t)
	args := []string{"dump", "catalog-info", dir, "Demo"}
	for _, bad := range [][]string{args[:3], append(args, "extra"), {"dump", "catalog-info", dir, "../Demo"}, {"dump", "catalog-info", dir, "1Demo"}} {
		if code := runCLI(bad, io.Discard, io.Discard); code != 2 {
			t.Fatal(bad, code)
		}
	}
	var out, stderr strings.Builder
	if code := runCLI(args, &out, &stderr); code != 1 || out.Len() != 0 || !strings.Contains(stderr.String(), "ChildObjects") {
		t.Fatal(code, out.String(), stderr.String())
	}
	if err := os.MkdirAll(filepath.Join(dir, "Catalogs/Demo/Ext"), 0700); err != nil {
		t.Fatal(err)
	}
	for file, text := range map[string]string{
		"Configuration.xml": `<MetaDataObject><Configuration><Properties><DefaultLanguage>Language.English</DefaultLanguage></Properties><ChildObjects><Catalog>Demo</Catalog></ChildObjects></Configuration></MetaDataObject>`,
		"Catalogs/Demo.xml": `<MetaDataObject><Catalog uuid="11111111-2222-3333-4444-555555555555"><Properties><Name>Demo</Name><Synonym><item><lang>ru</lang><content>Пример</content></item></Synonym><Hierarchical>false</Hierarchical><CodeType>String</CodeType><CodeLength>0</CodeLength><DescriptionLength/></Properties></Catalog></MetaDataObject>`,
	} {
		if err := os.WriteFile(filepath.Join(dir, file), []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	const path = "Catalogs/Demo/Ext/ObjectModule.bsl"
	for _, suffix := range []string{"файл не найден", path} {
		if suffix == path {
			if err := os.WriteFile(filepath.Join(dir, path), nil, 0600); err != nil {
				t.Fatal(err)
			}
		}
		stderr.Reset()
		out.Reset()
		want := `Справочник: Demo
Синоним (ru): "Пример"
XML: Catalogs/Demo.xml
UUID: 11111111-2222-3333-4444-555555555555
ConfigVersions: нет записи об объекте, UUID не сверён
Модуль объекта: ` + suffix + `
Catalog/Properties:
  Hierarchical: "false"
  CodeType: "String"
  CodeLength: "0"
  DescriptionLength: ""
  DefaultPresentation: нет элемента
`
		if code := runCLI(args, &out, &stderr); code != 0 || out.String() != want || stderr.Len() != 0 {
			t.Fatal(code, out.String(), stderr.String())
		}
	}
}

func TestCatalogsCLI(t *testing.T) {
	dir := cliSnapshot(t)
	args := []string{"dump", "catalogs", dir}
	for _, bad := range [][]string{args[:2], append(args, "extra"), {"dump", "catalogs", "--dry-run"}} {
		if code := runCLI(bad, io.Discard, io.Discard); code != 2 {
			t.Fatal(bad, code)
		}
	}
	var out, stderr strings.Builder
	if code := runCLI(args, &out, &stderr); code != 0 || out.String() != "Справочники не найдены.\n" || stderr.Len() != 0 {
		t.Fatal(code, out.String(), stderr.String())
	}
	if err := os.MkdirAll(filepath.Join(dir, "Catalogs/Товары/Ext"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "Catalogs/Товары/Ext/ObjectModule.bsl"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runCLI(args, &out, &stderr); code != 0 || strings.Join(strings.Fields(out.String()), " ") != "Имя Объявлений XML Модулей объекта Товары 0 нет 1" || stderr.Len() != 0 {
		t.Fatal(code, out.String(), stderr.String())
	}
	if err := os.WriteFile(filepath.Join(dir, "Z.xml"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if code := runCLI(args, &out, &stderr); code != 1 || out.Len() != 0 || !strings.Contains(stderr.String(), "Z.xml") {
		t.Fatal(code, out.String(), stderr.String())
	}
}

func TestCatalogAttributesCLI(t *testing.T) {
	dir := cliSnapshot(t)
	args := []string{"dump", "catalog-attributes", dir, "Demo"}
	for _, bad := range [][]string{args[:3], append(args, "extra"), {"dump", "catalog-attributes", dir, "../Demo"}} {
		if code := runCLI(bad, io.Discard, io.Discard); code != 2 {
			t.Fatal(bad, code)
		}
	}
	write := setupCatalogCLI(t, dir)
	const attr = `<Attribute><Properties><Name>Цена</Name></Properties></Attribute>`
	for _, tc := range []struct {
		children, want string
		code           int
	}{
		{"", "Собственные реквизиты в XML не найдены.\n", 0},
		{attr, "Цена\n", 0},
		{attr + attr, "", 1},
	} {
		write("Catalogs/Demo.xml", `<MetaDataObject><Catalog uuid="11111111-2222-3333-4444-555555555555"><Properties><Name>Demo</Name></Properties><ChildObjects>`+tc.children+`</ChildObjects></Catalog></MetaDataObject>`)
		var out, stderr strings.Builder
		if code := runCLI(args, &out, &stderr); code != tc.code || out.String() != tc.want || (stderr.Len() == 0) != (code == 0) {
			t.Fatal(code, out.String(), stderr.String())
		}
	}
}

func setupCatalogCLI(t *testing.T, dir string) func(string, string) {
	t.Helper()
	if err := os.Mkdir(filepath.Join(dir, "Catalogs"), 0700); err != nil {
		t.Fatal(err)
	}
	write := func(file, text string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, file), []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("Configuration.xml", `<MetaDataObject><Configuration><Properties><DefaultLanguage>Language.English</DefaultLanguage></Properties><ChildObjects><Catalog>Demo</Catalog></ChildObjects></Configuration></MetaDataObject>`)
	return write
}

func TestCatalogAttributeInfoCLI(t *testing.T) {
	dir := cliSnapshot(t)
	write := setupCatalogCLI(t, dir)
	args := []string{"dump", "catalog-attribute-info", dir, "Demo", "Цена"}
	check := func(args []string, wantCode int, want string) {
		t.Helper()
		var out, stderr strings.Builder
		if code := runCLI(args, &out, &stderr); code != wantCode || out.String() != want || (stderr.Len() == 0) != (code == 0) {
			t.Fatal(code, out.String(), stderr.String())
		}
	}
	check(args[:4], 2, "")
	check(append(args, "x"), 2, "")
	check(append(args[:4:4], "../x"), 2, "")
	const doc = `<MetaDataObject><Catalog uuid="11111111-2222-3333-4444-555555555555"><Properties><Name>Demo</Name></Properties><ChildObjects><Attribute uuid="12345678-1234-1234-1234-123456789abc"><Properties><Name>Цена</Name><Type><Type>xs:decimal</Type><NumberQualifiers><Digits>15</Digits><FractionDigits>0</FractionDigits></NumberQualifiers></Type></Properties></Attribute></ChildObjects></Catalog></MetaDataObject>`
	write("Catalogs/Demo.xml", doc)
	const want = `Справочник: Demo
Реквизит: Цена
Синоним (ru): нет элемента
UUID: 12345678-1234-1234-1234-123456789abc
ConfigVersions: нет записи о реквизите, UUID не сверён
Properties/Type:
  Type: "xs:decimal"
  NumberQualifiers:
    Digits: "15"
    FractionDigits: "0"
`
	check(args, 0, want)
	// Self-reference with the prefix declared on the document root.
	const gen = `<GeneratedType name="CatalogRef.Demo" category="Ref"/>`
	refDoc := strings.NewReplacer("<MetaDataObject>", `<MetaDataObject xmlns:c="http://v8.1c.ru/8.1/data/enterprise/current-config">`, "xs:decimal", "c:CatalogRef.Demo", "<ChildObjects>", "<InternalInfo>"+gen+"</InternalInfo><ChildObjects>").Replace(doc)
	for _, tc := range []struct{ generated, status string }{
		{gen, "    Целевой объект: Справочник.Demo\n    XML: Catalogs/Demo.xml\n    Связь: подтверждена"},
		{"", "    Ссылка на справочник: не подтверждена"},
		{gen + gen, "    Ссылка на справочник: неоднозначна"},
	} {
		write("Catalogs/Demo.xml", strings.Replace(refDoc, gen, tc.generated, 1))
		check(args, 0, strings.Replace(want, `"xs:decimal"`, "\"c:CatalogRef.Demo\"\n"+tc.status, 1))
	}
	write("Catalogs/Demo.xml", doc)
	const versions = `<ConfigDumpInfo format="Hierarchical"><ConfigVersions><Metadata name="Catalog.Demo" id="11111111-2222-3333-4444-555555555555"><Metadata name="Catalog.Demo.Attribute.Цена" id="12345678-1234-1234-1234-123456789abc"/></Metadata></ConfigVersions></ConfigDumpInfo>`
	write("ConfigDumpInfo.xml", strings.Replace(versions, "789abc", "789abd", 1))
	check(args, 1, "")
	write("ConfigDumpInfo.xml", versions)
	check(args, 0, strings.Replace(want, "нет записи о реквизите, UUID не сверён", "UUID реквизита совпадает", 1))
	check(append(args[:4:4], "Нет"), 1, "")
	write("Catalogs/Demo.xml", strings.Replace(doc, "xs:decimal", "", 1))
	check(args, 1, "")
}

func TestCatalogRefsCLI(t *testing.T) {
	dir := cliSnapshot(t)
	write := setupCatalogCLI(t, dir)
	args := []string{"dump", "catalog-refs", dir, "Demo"}
	check := func(argv []string, wantCode int, want string) {
		t.Helper()
		var out, stderr strings.Builder
		code := runCLI(argv, &out, &stderr)
		if code != wantCode || (stderr.Len() == 0) != (code == 0) || strings.Join(strings.Fields(out.String()), " ") != want {
			t.Fatal(code, out.String(), stderr.String())
		}
	}
	check(args[:3], 2, "")
	check(append(args, "x"), 2, "")
	check([]string{"dump", "catalog-refs", dir, "../Demo"}, 2, "")
	check(args, 1, "")
	const gen = `<GeneratedType name="CatalogRef.Demo" category="Ref"/>`
	const doc = `<MetaDataObject xmlns:c="http://v8.1c.ru/8.1/data/enterprise/current-config"><Catalog uuid="11111111-2222-3333-4444-555555555555"><Properties><Name>Demo</Name></Properties><InternalInfo>` + gen + `</InternalInfo><ChildObjects><Attribute uuid="12345678-1234-1234-1234-123456789abc"><Properties><Name>Родитель</Name><Type><Type>c:CatalogRef.Demo</Type></Type></Properties></Attribute></ChildObjects></Catalog></MetaDataObject>`
	const file = "Catalogs/Demo.xml"
	back := []string{"dump", "catalog-backrefs", dir, "Demo"}
	check(back[:3], 2, "")
	check(append(back, "extra"), 2, "")
	check([]string{"dump", "catalog-backrefs", dir, "../Demo"}, 2, "")
	check([]string{"dump", "catalog-backrefs", dir, "Missing"}, 1, "")
	check(back, 1, "")
	const row = `Реквизит Type Целевой объект Связь Родитель "c:CatalogRef.Demo" `
	write(file, strings.Replace(doc, "c:CatalogRef.Demo", "xs:string", 1))
	check(args, 0, "В собственных реквизитах ссылки на справочники не найдены.")
	check(back, 0, "В собственных реквизитах справочников подтверждённых ссылок на цель не найдено.")
	write(file, doc)
	check(args, 0, row+"Справочник.Demo подтверждена")
	check(back, 0, `Справочник-источник Реквизит Type Demo Родитель "c:CatalogRef.Demo"`)
	write(file, strings.Replace(doc, gen, "", 1))
	check(args, 0, row+"— не подтверждена")
	check(back, 1, "")
	write(file, strings.Replace(doc, gen, gen+gen, 1))
	check(args, 0, row+"— неоднозначна")
	check(back, 1, "")
	write(file, strings.Replace(doc, "</ChildObjects>", `<Attribute uuid="22222222-2222-3333-4444-555555555555"><Properties><Name>Ошибка</Name></Properties></Attribute></ChildObjects>`, 1))
	check(args, 1, "")
	check(back, 1, "")
	write(file, doc)
	write("Z.xml", "<")
	check(back, 1, "")
	check(args, 1, "")
}
