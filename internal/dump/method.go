package dump

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// Only line-leading declarations. Continuations of BSL strings start with |.
var methodStart = regexp.MustCompile(`(?i)^(?:(?:Асинх|Async)\s+)?(Процедура|Procedure|Функция|Function)\s+([\pL_][\pL\p{Nd}_]*)\s*(?:\(|$)`)
var methodEnd = regexp.MustCompile(`(?i)^(КонецПроцедуры|EndProcedure|КонецФункции|EndFunction)\s*;?$`)

type MethodRange struct {
	Path, Kind, Name string
	First, Last      int
}

// Methods locates declarations in the snapshot, not compiled or active handlers.
func Methods(dir, name string) ([]MethodRange, error) {
	if !identifier.MatchString(name) {
		return nil, errors.New("ожидалось имя метода BSL")
	}
	paths, err := Modules(dir)
	if err != nil {
		return nil, err
	}
	var result []MethodRange
	for _, path := range paths {
		var current MethodRange
		var problem error
		err := scanBSL(dir, path, 0, func(n int, line string) {
			if problem != nil {
				return
			}
			code, _, _ := strings.Cut(line, "//")
			code = strings.TrimSpace(code)
			start := methodStart.FindStringSubmatch(code)
			if current.First == 0 {
				if start != nil && strings.EqualFold(start[2], name) {
					current = MethodRange{Path: path, Kind: start[1], Name: start[2], First: n}
				}
				return
			}
			end := methodEnd.FindStringSubmatch(code)
			if start == nil && end == nil {
				return
			}
			isFunc := strings.EqualFold(current.Kind, "Функция") || strings.EqualFold(current.Kind, "Function")
			endsFunc := end != nil && (strings.EqualFold(end[1], "КонецФункции") || strings.EqualFold(end[1], "EndFunction"))
			if start != nil || isFunc != endsFunc {
				problem = fmt.Errorf("%q:%d: неоднозначная граница метода со строки %d", path, n, current.First)
				return
			}
			current.Last = n
			result = append(result, current)
			current = MethodRange{}
		})
		if err != nil {
			return nil, err
		}
		if problem != nil {
			return nil, problem
		}
		if current.First != 0 {
			return nil, fmt.Errorf("%q:%d: не найден конец метода", path, current.First)
		}
	}
	return result, nil
}
