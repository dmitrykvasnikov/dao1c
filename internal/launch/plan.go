// Package launch builds argument vectors without starting any process.
package launch

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/dmitrykvasnikov/dao1c/internal/infobase"
	"github.com/dmitrykvasnikov/dao1c/internal/platform"
)

type Plan struct {
	Number  int
	Program string
	Args    []string
	Action  string
}

// A zero number requests a unique, exact match by directory version.
func selectNumber(cs []platform.Candidate, version string, number int) (int, error) {
	if number != 0 {
		if number < 1 || number > len(cs) {
			return 0, fmt.Errorf("в текущем списке нет платформы №%d (найдено: %d)", number, len(cs))
		}
		return number, nil
	}
	if version == "" {
		return 0, errors.New("у базы не задана Version; укажите --platform N")
	}
	for i, c := range cs {
		if c.PathVersion == version {
			if number != 0 {
				return 0, errors.New("с Version совпадают несколько платформ; укажите --platform N")
			}
			number = i + 1
		}
	}
	if number == 0 {
		return 0, errors.New("нет точного совпадения с Version; укажите --platform N")
	}
	return number, nil
}

func Build(action string, entry infobase.Entry, cs []platform.Candidate, number int) (Plan, error) {
	var mode string
	switch action {
	case "open":
		mode = "ENTERPRISE"
	case "designer", "check", "dump":
		mode = "DESIGNER"
	default:
		return Plan{}, errors.New("неизвестный режим запуска")
	}
	n, err := selectNumber(cs, entry.Version, number)
	if err != nil {
		return Plan{}, err
	}
	c := cs[n-1]
	var program string
	for _, name := range []string{"1cv8", "1cv8t"} {
		if slices.Contains(c.Executables, name) {
			program = filepath.Join(c.Dir, name)
			break
		}
	}
	if program == "" {
		return Plan{}, fmt.Errorf("у платформы №%d нет исполняемого 1cv8 или 1cv8t", n)
	}
	var target string
	switch {
	case entry.File != "" && entry.Server == "" && entry.Ref == "":
		target = "/F" + entry.File
	case entry.File == "" && entry.Server != "" && entry.Ref != "" && !strings.ContainsAny(entry.Server+entry.Ref, `\`):
		target = "/S" + entry.Server + `\` + entry.Ref
	default:
		return Plan{}, errors.New("неполные или неоднозначные параметры подключения")
	}
	p := Plan{Action: action, Number: n, Program: program, Args: []string{mode, target, "/Lru", "/VLru_RU"}}
	if action == "check" || action == "dump" {
		if filepath.Base(program) != "1cv8" {
			return Plan{}, errors.New("для пакетной операции нужен 1cv8")
		}
	}
	if action == "check" {
		p.Args = append(p.Args, "/CheckConfig", "-ThinClient", "-Server")
	}
	return p, nil
}

func (p Plan) DumpArgs(dir, log string) []string {
	return append(slices.Clone(p.Args), "/DumpConfigToFiles", dir, "-Format", "Hierarchical", "/Out", log)
}

// Preview never exposes the registration's connection parameters.
func (p Plan) Preview() []string {
	args := slices.Clone(p.Args)
	if strings.HasPrefix(args[1], "/F") {
		args[1] = "/F<каталог>"
	} else {
		args[1] = `/S<сервер>\<база>`
	}
	if p.Action == "dump" {
		p.Args = args
		return p.DumpArgs("<каталог выгрузки>", "<журнал>")
	}
	if p.Action == "check" {
		args = append(args, "/Out", "<журнал>")
	}
	return args
}
