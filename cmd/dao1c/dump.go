package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/dmitrykvasnikov/dao1c/internal/dump"
	"github.com/dmitrykvasnikov/dao1c/internal/launch"
)

// Resolve links before checking ancestors. The selected parent must already exist.
func dumpRoot(root, base string) (string, error) {
	if !filepath.IsAbs(root) {
		return "", errors.New("нужен абсолютный --out-root")
	}
	root, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(root)
	if err != nil || !info.IsDir() {
		return "", errors.New("нужен существующий каталог выгрузок")
	}
	source, err := os.Stat(base)
	if err != nil {
		return "", errors.New("каталог базы недоступен")
	}
	for dir := root; ; dir = filepath.Dir(dir) {
		ancestor, err := os.Stat(dir)
		if err != nil {
			return "", err
		}
		if os.SameFile(ancestor, source) {
			return "", errors.New("выберите каталог вне базы")
		}
		if _, err := os.Lstat(filepath.Join(dir, ".git")); !os.IsNotExist(err) {
			return "", errors.New("выберите каталог вне репозитория Git")
		}
		if filepath.Dir(dir) == dir {
			break
		}
	}
	return root, nil
}

func runDump(out io.Writer, p launch.Plan, root string, run func(string, ...string) error) error {
	dir, err := os.MkdirTemp(root, "dump-*")
	if err != nil {
		return err
	}
	dest, log := filepath.Join(dir, "xml"), filepath.Join(dir, "dump.log")
	if err = os.Mkdir(dest, 0700); err != nil {
		return err
	}
	if _, err = fmt.Fprintf(out, "Выгрузка: %s\nЖурнал /Out: %s\n", field(dest), field(log)); err != nil {
		return err
	}
	processErr := run(p.Program, p.DumpArgs(dest, log)...)
	if processErr != nil {
		processErr = fmt.Errorf("ошибка процесса 1С: %w", processErr)
	} else if _, err = fmt.Fprintln(out, "Процесс 1С завершён с кодом 0."); err != nil {
		return err
	}
	logErr := dumpJournal(log)
	if logErr == nil {
		_, err = fmt.Fprintln(out, "Журнал выгрузки: только UTF-8 BOM.")
	}
	return errors.Join(processErr, logErr, err, verifyDump(out, dest))
}

func verifyDump(out io.Writer, dir string) error {
	summary, err := dump.Verify(dir)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "Hierarchical: разобрано XML: %d. Код языка по умолчанию: %q. Полнота конфигурации не проверялась.\n", summary.XMLCount, summary.LanguageCode)
	return err
}

func dumpJournal(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return errors.New("журнал выгрузки отсутствует или недоступен")
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, 4))
	if err != nil || string(data) != "\ufeff" {
		return errors.New("журнал отличается от R10a; требуется ручная проверка")
	}
	return nil
}

func listModules(out io.Writer, dir string) error {
	paths, err := dump.Modules(dir)
	if err != nil {
		return err
	}
	if len(paths) == 0 {
		_, err = fmt.Fprintln(out, "Файлы BSL не найдены.")
		return err
	}
	for _, path := range paths {
		if _, err := fmt.Fprintln(out, field(path)); err != nil {
			return err
		}
	}
	return nil
}

func showModule(out io.Writer, dir, name string) error {
	m, err := dump.CommonModule(dir, name)
	if err != nil {
		return err
	}
	yesNo := func(v bool) string {
		if v {
			return "Да"
		}
		return "Нет"
	}
	_, err = fmt.Fprintf(out, `Общий модуль: %s
Синоним (ru): %s
UUID: %s
ConfigVersions: %s

Контексты выполнения:
  Сервер: %s
  Управляемый клиент: %s
  Обычный клиент: %s
  Внешнее соединение: %s

Свойства:
  Глобальный: %s
  Вызов сервера: %s
  Привилегированный: %s

Исходный код: %s
`, m.Name, field(m.Synonym), m.UUID, versionStatus(m.VersionMatched), yesNo(m.Server), yesNo(m.ClientManagedApplication), yesNo(m.ClientOrdinaryApplication), yesNo(m.ExternalConnection), yesNo(m.Global), yesNo(m.ServerCall), yesNo(m.Privileged), m.Path)
	return err
}

func listCommonModules(out io.Writer, dir string) error {
	rows, err := dump.CommonModules(dir)
	if err != nil {
		return err
	}
	return printPresence(out, rows, "Общие модули не найдены.", "Файлов BSL")
}

func listCatalogs(out io.Writer, dir string) error {
	rows, err := dump.Catalogs(dir)
	if err != nil {
		return err
	}
	return printPresence(out, rows, "Справочники не найдены.", "Модулей объекта")
}

func xmlNameStatus(r dump.ModulePresence) string {
	if r.NameMatched {
		return "имя совпало"
	}
	if r.HasXML {
		return "имя не подтверждено"
	}
	return "нет"
}

func listDocuments(out io.Writer, dir string) error {
	rows, err := dump.Documents(dir)
	if err != nil {
		return err
	}
	if len(rows) == 0 {
		_, err = fmt.Fprintln(out, "Документы не найдены.")
		return err
	}
	w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "Имя\tОбъявлений в Configuration.xml\tXML\tСиноним (ru)\tПуть XML\tМодулей объекта")
	for _, r := range rows {
		label := "не проверен"
		if r.Confirmed() {
			label = xmlProperty(r.Synonym)
		}
		fmt.Fprintf(w, "%s\t%d\t%s\t%s\t%s\t%d\n", field(r.Name), r.Declarations, xmlNameStatus(r.ModulePresence), label, field(r.XMLPath), r.BSLFiles)
	}
	return w.Flush()
}

func printPresence(out io.Writer, rows []dump.ModulePresence, empty, heading string) error {
	if len(rows) == 0 {
		_, err := fmt.Fprintln(out, empty)
		return err
	}
	w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "Имя\tОбъявлений\tXML\t"+heading)
	for _, r := range rows {
		fmt.Fprintf(w, "%s\t%d\t%s\t%d\n", field(r.Name), r.Declarations, xmlNameStatus(r), r.BSLFiles)
	}
	return w.Flush()
}

func printSource(out io.Writer, first int, lines []string) error {
	var text strings.Builder
	for i, line := range lines {
		writeSourceLine(&text, first+i, line)
		if text.Len() > maxOutputBytes {
			return errors.New("вывод превышает 32 КиБ, сократите диапазон строк")
		}
	}
	_, err := io.WriteString(out, text.String())
	return err
}

const maxOutputBytes = 32 * 1024

func writeSourceLine(text *strings.Builder, number int, line string) {
	fmt.Fprintf(text, "%d: ", number)
	for _, r := range line {
		if strconv.IsPrint(r) {
			text.WriteRune(r)
		} else {
			quoted := strconv.QuoteRune(r)
			text.WriteString(quoted[1 : len(quoted)-1])
		}
	}
	text.WriteByte('\n')
}

func showMatches(out io.Writer, dir, name, query string) error {
	result, err := dump.FindModuleLines(dir, name, query)
	if err != nil {
		return err
	}
	return printMatches(out, result, false)
}

func showFileMatches(out io.Writer, dir, query string) error {
	result, err := dump.FindLines(dir, query)
	if err != nil {
		return err
	}
	return printMatches(out, result, true)
}

func printMatches(out io.Writer, result dump.Matches, withPath bool) error {
	if result.Total == 0 {
		_, err := fmt.Fprintln(out, "Совпадений нет.")
		return err
	}
	var text strings.Builder
	for i, hit := range result.Lines {
		var row strings.Builder
		if withPath {
			path := hit.Path
			if strings.IndexFunc(path, func(r rune) bool { return !strconv.IsPrint(r) }) >= 0 || strings.ContainsAny(path, `:\"`) {
				path = strconv.Quote(path)
			}
			row.WriteString(path)
			row.WriteByte(':')
		}
		prefix := row.String()
		writeSourceLine(&row, hit.Number, hit.Text)
		// Reserve space for the summary, even if the first line is too long.
		if text.Len()+row.Len() > maxOutputBytes-256 {
			if text.Len()+len(prefix) <= maxOutputBytes-256 {
				fmt.Fprintf(&text, "%s%d: [строка не помещается в вывод]\n", prefix, hit.Number)
			}
			break
		}
		text.WriteString(row.String())
		if i+1 == result.Total {
			_, err := io.WriteString(out, text.String())
			return err
		}
	}
	fmt.Fprintf(&text, "Вывод ограничен. Всего строк с совпадениями: %d.\n", result.Total)
	_, err := io.WriteString(out, text.String())
	return err
}

func versionStatus(matched bool) string {
	if matched {
		return "UUID объекта совпадает"
	}
	return "нет записи об объекте, UUID не сверён"
}

func xmlProperty(value *string) string {
	if value == nil {
		return "нет элемента"
	}
	return strconv.Quote(*value)
}

func showCatalog(out io.Writer, dir, name string) error {
	c, err := dump.Catalog(dir, name)
	if err != nil {
		return err
	}
	path := c.ModulePath
	if path == "" {
		path = "файл не найден"
	}
	_, err = fmt.Fprintf(out, `Справочник: %s
Синоним (ru): %s
XML: %s
UUID: %s
ConfigVersions: %s
Модуль объекта: %s
Catalog/Properties:
  Hierarchical: %s
  CodeType: %s
  CodeLength: %s
  DescriptionLength: %s
  DefaultPresentation: %s
`, c.Name, xmlProperty(c.Synonym), c.XMLPath, c.UUID, versionStatus(c.VersionMatched), path,
		xmlProperty(c.Hierarchical), xmlProperty(c.CodeType), xmlProperty(c.CodeLength),
		xmlProperty(c.DescriptionLength), xmlProperty(c.DefaultPresentation))
	return err
}

func listCatalogAttributes(out io.Writer, dir, name string) error {
	names, err := dump.CatalogAttributes(dir, name)
	if err != nil {
		return err
	}
	if len(names) == 0 {
		_, err = fmt.Fprintln(out, "Собственные реквизиты в XML не найдены.")
	} else {
		_, err = fmt.Fprintln(out, strings.Join(names, "\n"))
	}
	return err
}

func showCatalogAttribute(out io.Writer, dir, catalog, name string) error {
	a, err := dump.CatalogAttribute(dir, catalog, name)
	if err != nil {
		return err
	}
	status := "нет записи о реквизите, UUID не сверён"
	if a.VersionMatched {
		status = "UUID реквизита совпадает"
	}
	var text strings.Builder
	fmt.Fprintf(&text, `Справочник: %s
Реквизит: %s
Синоним (ru): %s
UUID: %s
ConfigVersions: %s
Properties/Type:
`, catalog, name, xmlProperty(a.Synonym), a.UUID, status)
	writeTypeParts(&text, a.Parts)
	_, err = io.WriteString(out, text.String())
	return err
}

func showDocumentFields(out io.Writer, dir, name, selector string) error {
	fields, err := dump.DocumentFields(dir, name, selector)
	if err != nil {
		return err
	}
	var text strings.Builder
	fmt.Fprintf(&text, "Документ: %s\nXML: Documents/%s.xml\n", name, name)
	if len(fields) == 0 {
		text.WriteString("Нет собственных полей.\n")
	}
	for _, f := range fields {
		if f.Section == "" {
			fmt.Fprintf(&text, "Шапка: %s\n", f.Name)
		} else {
			fmt.Fprintf(&text, "Колонка: %s.%s\n", f.Section, f.Name)
		}
		fmt.Fprintf(&text, "  Источник: %s/Properties/Type\n", f.Source)
		writeTypeParts(&text, f.Parts)
	}
	_, err = io.WriteString(out, text.String())
	return err
}

func writeTypeParts(text *strings.Builder, parts []dump.TypePart) {
	for _, part := range parts {
		if part.Value != "" {
			fmt.Fprintf(text, "  %s: %q\n", part.Kind, part.Value)
			if ref := part.Reference; ref != nil {
				switch {
				case ref.Ambiguous:
					text.WriteString("    Ссылка на справочник: неоднозначна\n")
				case ref.Name == "":
					text.WriteString("    Ссылка на справочник: не подтверждена\n")
				default:
					fmt.Fprintf(text, "    Целевой объект: Справочник.%s\n    XML: %s\n    Связь: подтверждена\n", ref.Name, ref.XMLPath)
				}
			}
			continue
		}
		fmt.Fprintf(text, "  %s:\n", part.Kind)
		for _, q := range part.Qualifiers {
			fmt.Fprintf(text, "    %s: %q\n", q.Name, q.Value)
		}
	}
}

func listCatalogRefs(out io.Writer, dir, catalog string) error {
	links, err := dump.CatalogRefs(dir, catalog)
	if err != nil {
		return err
	}
	if len(links) == 0 {
		_, err = fmt.Fprintln(out, "В собственных реквизитах ссылки на справочники не найдены.")
		return err
	}
	w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "Реквизит\tType\tЦелевой объект\tСвязь")
	for _, link := range links {
		target, status := "—", "не подтверждена"
		if link.Target.Ambiguous {
			status = "неоднозначна"
		} else if link.Target.Name != "" {
			target = "Справочник." + link.Target.Name
			status = "подтверждена"
		}
		fmt.Fprintf(w, "%s\t%q\t%s\t%s\n", link.Attribute, link.Type, target, status)
	}
	return w.Flush()
}

func listCatalogBackrefs(out io.Writer, dir, target string) error {
	rows, err := dump.CatalogBackrefs(dir, target)
	if err != nil {
		return err
	}
	if len(rows) == 0 {
		_, err = fmt.Fprintln(out, "В собственных реквизитах справочников подтверждённых ссылок на цель не найдено.")
		return err
	}
	w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "Справочник-источник\tРеквизит\tType")
	for _, r := range rows {
		fmt.Fprintf(w, "%s\t%s\t%q\n", r.Source, r.Attribute, r.Type)
	}
	return w.Flush()
}

func showAccumulationRegister(out io.Writer, dir, name string) error {
	r, err := dump.AccumulationRegister(dir, name)
	if err != nil {
		return err
	}
	var text strings.Builder
	fmt.Fprintf(&text, "Регистр накопления: %s\nXML: AccumulationRegisters/%s.xml\nAccumulationRegister/Properties/RegisterType: %s\n", name, name, r.Kind)
	fields := func(label, kind string, items []dump.RegisterField) {
		for _, f := range items {
			fmt.Fprintf(&text, "%s: %s\n  Источник: AccumulationRegister/ChildObjects/%s[%s]/Properties/Type\n", label, f.Name, kind, f.Name)
			writeTypeParts(&text, f.Parts)
		}
	}
	fields("Измерение", "Dimension", r.Dimensions)
	fields("Ресурс", "Resource", r.Resources)
	fmt.Fprintf(&text, "Регистраторы среди объявленных документов: %d\n", len(r.Recorders))
	for _, d := range r.Recorders {
		fmt.Fprintf(&text, "  Документ.%s — Documents/%s.xml\n    Document/Properties/Posting: %s\n    Document/Properties/RegisterRecords/Item: AccumulationRegister.%s\n", d.Document, d.Document, d.Posting, name)
	}
	text.WriteString("Связь в метаданных не подтверждает запись движений.\n")
	_, err = io.WriteString(out, text.String())
	return err
}

func showMethods(out io.Writer, dir, name string) error {
	methods, err := dump.Methods(dir, name)
	if err != nil {
		return err
	}
	var text strings.Builder
	if len(methods) == 0 {
		text.WriteString("Совпадений нет.\n")
	}
	for _, m := range methods {
		fmt.Fprintf(&text, "%q:%d-%d: %s %s\n", m.Path, m.First, m.Last, m.Kind, m.Name)
		if text.Len() > maxOutputBytes {
			return errors.New("список методов превышает 32 КиБ")
		}
	}
	_, err = io.WriteString(out, text.String())
	return err
}

func showCalls(out io.Writer, dir, path string, first, last int) error {
	calls, err := dump.Calls(dir, path, first, last)
	if err != nil {
		return err
	}
	var text strings.Builder
	if len(calls) == 0 {
		text.WriteString("Кандидатов нет.\n")
	}
	for _, c := range calls {
		fmt.Fprintf(&text, "%q:%d: кандидат %s.%s(\n", c.Path, c.Line, c.Receiver, c.Method)
		if text.Len() > maxOutputBytes {
			return errors.New("список кандидатов превышает 32 КиБ, сократите диапазон строк")
		}
	}
	_, err = io.WriteString(out, text.String())
	return err
}

func showSubscriptions(out io.Writer, dir, event string) error {
	subs, err := dump.Subscriptions(dir, event)
	if err != nil {
		return err
	}
	var text strings.Builder
	if len(subs) == 0 {
		text.WriteString("Совпадений нет.\n")
	}
	for _, sub := range subs {
		fmt.Fprintf(&text, "%q: Event=%s Handler=%q\n", sub.Path, sub.Event, sub.Handler)
		for _, source := range sub.Sources {
			fmt.Fprintf(&text, "  Source/%s=%q\n", source.Kind, source.Value)
			if text.Len() > maxOutputBytes {
				return errors.New("список подписок превышает 32 КиБ")
			}
		}
	}
	_, err = io.WriteString(out, text.String())
	return err
}

func showAdoption(out io.Writer, base, extension, name string) error {
	a, err := dump.DocumentAdoption(base, extension, name)
	if err != nil {
		return err
	}
	module := func(present bool) string {
		if !present {
			return "нет по ожидаемому пути"
		}
		return a.ModulePath
	}
	_, err = fmt.Fprintf(out, "Основа %q: %s UUID=%s\n  Модуль объекта: %s\nРасширение %q: %s UUID=%s\n  ObjectBelonging=Adopted ExtendedConfigurationObject=%s\n  Модуль объекта: %s\n", base, a.XMLPath, a.BaseID, module(a.BaseModule), extension, a.XMLPath, a.ExtensionID, a.TargetID, module(a.ExtensionModule))
	return err
}
