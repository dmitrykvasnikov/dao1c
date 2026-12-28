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
	"github.com/dmitrykvasnikov/dao1c/internal/platform"
)

func main() {
	os.Exit(runCLI(os.Args[1:], os.Stdout, os.Stderr))
}

const dumpUsage = "dump verify <каталог XML> | dump accumulation-register-info <каталог XML> <регистр> | dump documents <каталог XML> | dump document-fields <каталог XML> <документ> [реквизит|часть.колонка] | dump document-adoption <основа> <расширение> <документ> | dump subscriptions <каталог XML> <событие XML> | dump methods <каталог XML> <имя метода> | dump modules <каталог XML> | dump common-modules <каталог XML> | dump catalogs <каталог XML> | dump catalog-attributes <каталог XML> <имя> | dump catalog-backrefs <каталог XML> <справочник> | dump catalog-refs <каталог XML> <справочник> | dump catalog-attribute-info <каталог XML> <справочник> <реквизит> | dump catalog-info <каталог XML> <имя> | dump module-info <каталог XML> <имя> | dump calls <каталог XML> <путь BSL> <первая> <последняя> | dump source <каталог XML> <путь BSL> <первая> <последняя> | dump module-source <каталог XML> <имя> <первая> <последняя> | dump find <каталог XML> <текст> | dump module-find <каталог XML> <имя> <текст>"

func runCLI(args []string, out, stderr io.Writer) int {
	list := len(args) == 2 && args[1] == "list"
	info := len(args) == 3 && args[1] == "info"
	var err error
	switch {
	case len(args) > 0 && args[0] == "dump":
		validDir := len(args) >= 3 && strings.TrimSpace(args[2]) != "" && !strings.HasPrefix(args[2], "-")
		switch {
		case validDir && len(args) == 3 && args[1] == "verify":
			err = verifyDump(out, args[2])
		case validDir && len(args) == 4 && args[1] == "accumulation-register-info":
			err = showAccumulationRegister(out, args[2], args[3])
		case validDir && len(args) == 3 && args[1] == "documents":
			err = listDocuments(out, args[2])
		case validDir && (len(args) == 4 || len(args) == 5) && args[1] == "document-fields":
			selector := ""
			if len(args) == 5 {
				selector = args[4]
				if selector == "" {
					err = dump.ErrDocumentField
					break
				}
			}
			err = showDocumentFields(out, args[2], args[3], selector)
		case validDir && len(args) == 5 && args[1] == "document-adoption":
			err = showAdoption(out, args[2], args[3], args[4])
		case validDir && len(args) == 4 && args[1] == "subscriptions":
			err = showSubscriptions(out, args[2], args[3])
		case validDir && len(args) == 4 && args[1] == "methods":
			err = showMethods(out, args[2], args[3])
		case validDir && len(args) == 3 && args[1] == "modules":
			err = listModules(out, args[2])
		case validDir && len(args) == 3 && args[1] == "common-modules":
			err = listCommonModules(out, args[2])
		case validDir && len(args) == 3 && args[1] == "catalogs":
			err = listCatalogs(out, args[2])
		case validDir && len(args) == 4 && args[1] == "catalog-attributes":
			err = listCatalogAttributes(out, args[2], args[3])
		case validDir && len(args) == 4 && args[1] == "catalog-backrefs":
			err = listCatalogBackrefs(out, args[2], args[3])
		case validDir && len(args) == 4 && args[1] == "catalog-refs":
			err = listCatalogRefs(out, args[2], args[3])
		case validDir && len(args) == 5 && args[1] == "catalog-attribute-info":
			err = showCatalogAttribute(out, args[2], args[3], args[4])
		case validDir && len(args) == 4 && args[1] == "catalog-info":
			err = showCatalog(out, args[2], args[3])
		case validDir && len(args) == 4 && args[1] == "module-info":
			err = showModule(out, args[2], args[3])
		case validDir && len(args) == 4 && args[1] == "find":
			err = showFileMatches(out, args[2], args[3])
		case validDir && len(args) == 5 && args[1] == "module-find":
			err = showMatches(out, args[2], args[3], args[4])
		case validDir && len(args) == 6 && (args[1] == "module-source" || args[1] == "source" || args[1] == "calls"):
			first, e1 := strconv.Atoi(args[4])
			last, e2 := strconv.Atoi(args[5])
			if e1 != nil || e2 != nil {
				err = dump.ErrSourceRange
			} else if args[1] == "calls" {
				err = showCalls(out, args[2], args[3], first, last)
			} else {
				read := dump.Source
				if args[1] == "module-source" {
					read = dump.ModuleSource
				}
				var lines []string
				lines, err = read(args[2], args[3], first, last)
				if err == nil {
					err = printSource(out, first, lines)
				}
			}
		default:
			fmt.Fprintln(stderr, "Использование: dao1c "+dumpUsage)
			return 2
		}
	case len(args) >= 2 && args[0] == "base" && (list || info || isLaunch(args[1])):
		err = runBase(out, args[1:])
	case (list || info) && args[0] == "platform":
		err = runPlatform(out, args[1:])
	default:
		fmt.Fprintln(stderr, "Использование: dao1c platform list | platform info <номер|полный путь> | base list | base info <номер> | "+launchUsage+" | "+dumpUsage)
		return 2
	}
	if err != nil {
		fmt.Fprintln(stderr, "dao1c:", err)
		if errors.Is(err, errSelector) || errors.Is(err, errBaseNumber) || errors.Is(err, errLaunchUsage) || errors.Is(err, dump.ErrModuleName) ||
			errors.Is(err, dump.ErrAdoption) || errors.Is(err, dump.ErrEventName) || errors.Is(err, dump.ErrRegisterName) || errors.Is(err, dump.ErrDocumentField) || errors.Is(err, dump.ErrCatalogName) || errors.Is(err, dump.ErrAttributeName) || errors.Is(err, dump.ErrSourcePath) || errors.Is(err, dump.ErrSourceRange) || errors.Is(err, dump.ErrFindText) {
			return 2
		}
		return 1
	}
	return 0
}

func runPlatform(out io.Writer, args []string) error {
	candidates, err := platform.List()
	if err != nil {
		return err
	}
	if args[0] == "list" {
		return printList(out, candidates)
	}
	return showInfo(out, candidates, args[1])
}

var errSelector = errors.New("укажите положительный номер платформы или полный путь из platform list")

func selectPlatform(candidates []platform.Candidate, key string) (int, error) {
	if filepath.IsAbs(key) {
		dir := filepath.Clean(key)
		for i, c := range candidates {
			if c.Dir == dir {
				return i, nil
			}
		}
		return -1, fmt.Errorf("в текущем списке нет платформы по пути %q", key)
	}
	n, err := strconv.Atoi(key)
	if err != nil || n < 1 {
		return -1, errSelector
	}
	if n > len(candidates) {
		return -1, fmt.Errorf("в текущем списке нет платформы №%d (найдено: %d)", n, len(candidates))
	}
	return n - 1, nil
}

func showInfo(out io.Writer, candidates []platform.Candidate, key string) error {
	i, err := selectPlatform(candidates, key)
	if err != nil {
		return err
	}
	c := candidates[i]
	var b strings.Builder
	fmt.Fprintf(&b, "Платформа №%d\nКаталог: %s\nВерсия (путь): %s\nАрхитектура (путь): %s\n", i+1, c.Dir, c.PathVersion, c.PathArch)
	if len(c.Executables) == 0 {
		b.WriteString("Известные исполняемые файлы не найдены.\n")
	}
	var failed bool
	for _, name := range c.Executables {
		h, err := platform.ReadELF(filepath.Join(c.Dir, name))
		if err != nil {
			fmt.Fprintf(&b, "  %s: не удалось прочитать ELF: %v\n", name, err)
			failed = true
			continue
		}
		fmt.Fprintf(&b, "  %s: %s, %s\n", name, h.Class, h.Machine)
	}
	if _, err := io.WriteString(out, b.String()); err != nil {
		return err
	}
	if failed {
		return errors.New("не все файлы удалось проверить")
	}
	return nil
}

func printList(out io.Writer, candidates []platform.Candidate) error {
	if len(candidates) == 0 {
		_, err := fmt.Fprintln(out, "Версионные каталоги не найдены.")
		return err
	}
	w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "№\tВерсия (путь)\tАрхитектура (путь)\tКаталог\tИсполняемые файлы")
	for i, c := range candidates {
		files := strings.Join(c.Executables, ", ")
		if files == "" {
			files = "—"
		}
		fmt.Fprintf(w, "%d\t%s\t%s\t%s\t%s\n", i+1, c.PathVersion, c.PathArch, c.Dir, files)
	}
	return w.Flush()
}
