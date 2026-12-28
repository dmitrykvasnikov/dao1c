package main

import (
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"text/tabwriter"
	"unicode"

	"github.com/dmitrykvasnikov/dao1c/internal/infobase"
)

var errBaseNumber = errors.New("укажите положительный номер базы из base list")

func runBase(out io.Writer, args []string) error {
	var n int
	var opts launchOptions
	if isLaunch(args[0]) {
		if len(args) < 2 {
			return errLaunchUsage
		}
		var err error
		opts, err = parseLaunch(args[2:])
		if err != nil {
			return err
		}
		needsRoot := args[0] == "dump" && !opts.dry
		if needsRoot != (opts.root != "") {
			return errLaunchUsage
		}
	}
	if args[0] != "list" {
		var err error
		n, err = strconv.Atoi(args[1])
		if err != nil || n < 1 {
			return errBaseNumber
		}
	}
	entries, err := infobase.List()
	if err != nil {
		return err
	}
	if n == 0 {
		return printBases(out, entries)
	}
	if n > len(entries) {
		return fmt.Errorf("в текущем списке нет базы №%d (найдено: %d)", n, len(entries))
	}
	if args[0] == "info" {
		return printBaseInfo(out, n, entries[n-1])
	}
	return runLaunch(out, args[0], n, entries[n-1], opts)
}

func baseKind(e infobase.Entry) string {
	switch {
	case e.File != "" && e.Server == "" && e.Ref == "":
		return "Файловая"
	case e.File == "" && e.Server != "" && e.Ref != "":
		return "Серверная"
	default:
		return "Не определён"
	}
}

func field(value string) string {
	if value == "" {
		return "—"
	}
	if strings.IndexFunc(value, unicode.IsControl) >= 0 {
		return strconv.Quote(value)
	}
	return value
}

func printBases(out io.Writer, entries []infobase.Entry) error {
	if len(entries) == 0 {
		_, err := fmt.Fprintln(out, "В ibases.v8i нет зарегистрированных баз.")
		return err
	}
	w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "№\tНазвание\tТип\tВерсия (настройка)\tПапка")
	for i, e := range entries {
		fmt.Fprintf(w, "%d\t%s\t%s\t%s\t%s\n", i+1, field(e.Name), baseKind(e), field(e.Version), field(e.Folder))
	}
	return w.Flush()
}

func printBaseInfo(out io.Writer, n int, e infobase.Entry) error {
	var b strings.Builder
	fmt.Fprintf(&b, "База №%d: %s\nТип: %s\nИсточник: ibases.v8i\nПапка: %s\nВерсия (настройка): %s\nID записи: %s\n", n, field(e.Name), baseKind(e), field(e.Folder), field(e.Version), field(e.ID))
	if e.File != "" {
		fmt.Fprintf(&b, "Путь: %s\n", field(e.File))
	}
	if e.Server != "" || e.Ref != "" {
		fmt.Fprintf(&b, "Сервер: %s\nИмя в кластере: %s\n", field(e.Server), field(e.Ref))
	}
	_, err := io.WriteString(out, b.String())
	return err
}
