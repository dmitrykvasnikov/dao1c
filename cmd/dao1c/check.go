package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/dmitrykvasnikov/dao1c/internal/launch"
)

// Keep the journal for local inspection, but never echo its potentially sensitive text.
func runCheck(out io.Writer, p launch.Plan, run func(string, ...string) error) error {
	dir, err := os.MkdirTemp("", "dao1c-check-*")
	if err != nil {
		return fmt.Errorf("не удалось создать каталог журнала: %w", err)
	}
	path := filepath.Join(dir, "check.log")
	if _, err = fmt.Fprintf(out, "Журнал /Out: %s\n", field(path)); err != nil {
		return err
	}
	processErr := run(p.Program, append(p.Args, "/Out", path)...)
	result, ok := checkResult(path)
	if _, err = fmt.Fprintln(out, result); err != nil {
		return err
	}
	if processErr != nil {
		return fmt.Errorf("ошибка процесса 1С: %w", processErr)
	}
	if !ok {
		return fmt.Errorf("процесс 1С завершён с кодом 0, но успешная проверка не подтверждена")
	}
	_, err = fmt.Fprintln(out, "Процесс 1С завершён с кодом 0.")
	return err
}

func checkResult(path string) (string, bool) {
	f, err := os.Open(path)
	if err != nil {
		return "Журнал отсутствует или недоступен.", false
	}
	defer f.Close()
	// Only the short, complete Russian success message from R10a is known.
	data, err := io.ReadAll(io.LimitReader(f, 4097))
	if err != nil {
		return "Не удалось прочитать журнал.", false
	}
	text := strings.TrimSpace(strings.TrimPrefix(string(data), "\uFEFF"))
	switch {
	case len(data) > 4096:
		return "Объёмный журнал: требуется разбор сообщений.", false
	case text == "":
		return "Журнал пуст.", false
	case text == "Ошибок не обнаружено":
		return "Журнал 1С: ошибок не обнаружено.", true
	default:
		return "В журнале другие сообщения: требуется разбор.", false
	}
}
