package dump

import (
	"bufio"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"
)

const maxSourceLines = 100

var ErrSourceRange = fmt.Errorf("нужны положительные номера строк от первой до последней, не более %d строк", maxSourceLines)

var ErrSourcePath = errors.New("укажите относительный путь BSL из dump modules с разделителем /")

func validRange(first, last int) bool {
	return first >= 1 && last >= first && last-first < maxSourceLines
}

// Source selects an exact inventory entry without normalizing the requested path.
func Source(dir, path string, first, last int) ([]string, error) {
	if err := checkSource(dir, path, first, last); err != nil {
		return nil, err
	}
	return readRange(dir, path, first, last)
}

func checkSource(dir, path string, first, last int) error {
	if !validRange(first, last) {
		return ErrSourceRange
	}
	if !fs.ValidPath(path) || !filepath.IsLocal(filepath.FromSlash(path)) || !strings.EqualFold(filepath.Ext(path), ".bsl") {
		return ErrSourcePath
	}
	paths, err := Modules(dir)
	if err != nil {
		return err
	}
	_, found := slices.BinarySearch(paths, path)
	if !found {
		return fmt.Errorf("%q: путь не найден в описи BSL", path)
	}
	return nil
}

// ModuleSource reads through last, not the rest of the module. Both bounds are inclusive.
func ModuleSource(dir, name string, first, last int) ([]string, error) {
	if !validRange(first, last) {
		return nil, ErrSourceRange
	}
	m, err := CommonModule(dir, name)
	if err != nil {
		return nil, err
	}
	return readRange(dir, m.Path, first, last)
}

func readRange(dir, path string, first, last int) ([]string, error) {
	lines := make([]string, 0, last-first+1)
	err := scanBSL(dir, path, last, func(n int, line string) {
		if n >= first {
			lines = append(lines, line)
		}
	})
	if err != nil {
		return nil, err
	}
	return lines, nil
}

var ErrFindText = errors.New("укажите непустой текст в UTF-8 без перевода строки")

type SourceLine struct {
	Path   string
	Number int
	Text   string
}

type Matches struct {
	Lines []SourceLine
	Total int
}

// FindModuleLines counts matching lines, not occurrences or BSL symbols.
func FindModuleLines(dir, name, text string) (Matches, error) {
	if !validQuery(text) {
		return Matches{}, ErrFindText
	}
	m, err := CommonModule(dir, name)
	if err != nil {
		return Matches{}, err
	}
	return findInFiles(dir, []string{m.Path}, text)
}

// FindLines searches every BSL path in the verified inventory, regardless of metadata.
func FindLines(dir, text string) (Matches, error) {
	if !validQuery(text) {
		return Matches{}, ErrFindText
	}
	paths, err := Modules(dir)
	if err != nil {
		return Matches{}, err
	}
	return findInFiles(dir, paths, text)
}

func validQuery(text string) bool {
	return utf8.ValidString(text) && strings.TrimSpace(text) != "" && !strings.ContainsAny(text, "\r\n")
}

func findInFiles(dir string, paths []string, text string) (Matches, error) {
	needle := strings.ToLower(text)
	var result Matches
	for _, path := range paths {
		err := scanBSL(dir, path, 0, func(n int, line string) {
			if strings.Contains(strings.ToLower(line), needle) {
				result.Total++
				if len(result.Lines) < maxSourceLines {
					result.Lines = append(result.Lines, SourceLine{Path: path, Number: n, Text: line})
				}
			}
		})
		if err != nil {
			return Matches{}, err
		}
	}
	return result, nil
}

// path comes from the verified inventory. last == 0 requests the entire file.
func scanBSL(dir, path string, last int, visit func(int, string)) error {
	f, err := os.OpenInRoot(dir, filepath.FromSlash(path))
	if err != nil {
		return fmt.Errorf("%q: не удалось открыть BSL", path)
	}
	defer f.Close()
	r := bufio.NewReader(f)
	if prefix, _ := r.Peek(3); string(prefix) == "\ufeff" {
		r.Discard(3)
	}
	scanner := bufio.NewScanner(r)
	n := 0
	for scanner.Scan() {
		n++
		if !utf8.Valid(scanner.Bytes()) {
			return fmt.Errorf("%q:%d: ожидался UTF-8", path, n)
		}
		visit(n, scanner.Text())
		if n == last {
			return nil
		}
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("%q:%d: %w", path, n+1, err)
	}
	if last == 0 {
		return nil
	}
	return fmt.Errorf("%q: запрошена строка %d, всего строк: %d", path, last, n)
}
