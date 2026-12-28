package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/dmitrykvasnikov/dao1c/internal/infobase"
	"github.com/dmitrykvasnikov/dao1c/internal/launch"
	"github.com/dmitrykvasnikov/dao1c/internal/platform"
)

const launchUsage = "base open|designer|check N [--platform N] [--dry-run] | base dump N [--platform N] (--dry-run | --out-root <абсолютный каталог>)"

var errLaunchUsage = errors.New("использование: dao1c " + launchUsage)

func isLaunch(action string) bool {
	return action == "open" || action == "designer" || action == "check" || action == "dump"
}

type launchOptions struct {
	number int
	dry    bool
	root   string
}

func parseLaunch(flags []string) (launchOptions, error) {
	var dry bool
	var root string
	var number int
	for len(flags) > 0 {
		switch flags[0] {
		case "--dry-run":
			if dry {
				return launchOptions{}, errLaunchUsage
			}
			dry = true
		case "--out-root":
			if root != "" || len(flags) < 2 || !filepath.IsAbs(flags[1]) {
				return launchOptions{}, errLaunchUsage
			}
			root = flags[1]
			flags = flags[1:]
		case "--platform":
			if number != 0 || len(flags) < 2 {
				return launchOptions{}, errLaunchUsage
			}
			n, err := strconv.Atoi(flags[1])
			if err != nil || n < 1 {
				return launchOptions{}, errLaunchUsage
			}
			number = n
			flags = flags[1:]
		default:
			return launchOptions{}, errLaunchUsage
		}
		flags = flags[1:]
	}
	return launchOptions{number, dry, root}, nil
}

func runLaunch(out io.Writer, action string, n int, e infobase.Entry, opts launchOptions) error {
	number := opts.number
	cs, err := platform.List()
	if err != nil {
		return err
	}
	plan, err := launch.Build(action, e, cs, number)
	if err != nil {
		return err
	}
	reason := "точное совпадение с Version"
	if number != 0 {
		reason = "явный выбор --platform"
	}
	c := cs[plan.Number-1]
	var b strings.Builder
	if opts.dry {
		b.WriteString("Предпросмотр без запуска 1С · ")
	} else {
		b.WriteString("Запрос запуска 1С · ")
	}
	fmt.Fprintf(&b, "база №%d (%s)\nПлатформа №%d: %s (%s)\nПрограмма: %s\nАргументы (подключение скрыто):\n", n, baseKind(e), plan.Number, c.PathVersion, reason, field(plan.Program))
	for i, arg := range plan.Preview() {
		fmt.Fprintf(&b, "  [%d] %s\n", i, arg)
	}
	if plan.Action == "dump" && opts.dry {
		b.WriteString("Выгрузка не выполнялась. Каталог и журнал не создавались.\n")
	} else if plan.Action == "check" && opts.dry {
		b.WriteString("Проверка не выполнялась. Журнал не создавался.\n")
	}
	if opts.root != "" {
		fmt.Fprintf(&b, "Корень выгрузок: %s\n", field(opts.root))
	}
	if _, err = io.WriteString(out, b.String()); err != nil || opts.dry {
		return err
	}
	return executePlan(os.Stdin, out, e, plan, opts.root, func(program string, args ...string) error { return exec.Command(program, args...).Run() })
}

func executePlan(in io.Reader, out io.Writer, e infobase.Entry, p launch.Plan, root string, run func(string, ...string) error) error {
	switch p.Action {
	case "open", "designer", "check", "dump":
	default:
		return errors.New("запуск операции запрещён; используйте --dry-run")
	}
	if filepath.Base(p.Program) != "1cv8" {
		return errors.New("для запуска нужен 1cv8; используйте --dry-run")
	}
	if e.File != "" && e.Server == "" && e.Ref == "" {
		if !filepath.IsAbs(e.File) {
			return errors.New("нужен абсолютный путь к файловой базе")
		}
		info, err := os.Stat(filepath.Join(e.File, "1Cv8.1CD"))
		if err != nil || !info.Mode().IsRegular() {
			return errors.New("не найден файл существующей базы 1Cv8.1CD")
		}
	} else if p.Action != "check" || e.Server == "" || e.Ref == "" || e.File != "" {
		return errors.New("для серверной базы разрешена только проверка; используйте --dry-run")
	}
	if p.Action == "dump" {
		var err error
		root, err = dumpRoot(root, e.File)
		if err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintf(out, "Для запуска введите название базы %q и нажмите Enter: ", e.Name); err != nil {
		return err
	}
	scanner := bufio.NewScanner(in)
	if !scanner.Scan() || scanner.Text() != e.Name || e.Name == "" {
		return errors.New("запуск не подтверждён")
	}
	if p.Action == "dump" {
		return runDump(out, p, root, run)
	}
	if p.Action == "check" {
		return runCheck(out, p, run)
	}
	if err := run(p.Program, p.Args...); err != nil {
		return fmt.Errorf("ошибка процесса 1С: %w", err)
	}
	_, err := fmt.Fprintln(out, "Процесс 1С завершён с кодом 0.")
	return err
}
