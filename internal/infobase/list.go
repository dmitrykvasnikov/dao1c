// Package infobase reads launcher registrations without opening databases.
package infobase

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"unicode/utf8"
)

// Entry stores only selected fields, never the raw connection string.
type Entry struct {
	Name, ID, Folder, Version string
	File, Server, Ref         string
}

func List() ([]Entry, error) {
	if runtime.GOOS != "linux" {
		return nil, errors.New("чтение списка баз пока доступно только на Linux")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	f, err := os.Open(filepath.Join(home, ".1C", "1cestart", "ibases.v8i"))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return parse(f)
}

func parse(r io.Reader) ([]Entry, error) {
	var entries []Entry
	var current Entry
	var connected bool
	scanner := bufio.NewScanner(r)
	for line := 1; scanner.Scan(); line++ {
		s := scanner.Text()
		if line == 1 {
			s = strings.TrimPrefix(s, "\ufeff")
		}
		if !utf8.ValidString(s) || strings.ContainsRune(s, 0) {
			return nil, fmt.Errorf("ibases.v8i:%d: ожидается UTF-8", line)
		}
		s = strings.TrimSpace(s)
		if s == "" || strings.HasPrefix(s, ";") || strings.HasPrefix(s, "#") {
			continue
		}
		if strings.HasPrefix(s, "[") {
			if !strings.HasSuffix(s, "]") || strings.TrimSpace(s[1:len(s)-1]) == "" {
				return nil, fmt.Errorf("ibases.v8i:%d: неверное имя секции", line)
			}
			if connected {
				entries = append(entries, current)
			}
			current = Entry{Name: s[1 : len(s)-1]}
			connected = false
			continue
		}
		key, value, ok := strings.Cut(s, "=")
		if !ok || current.Name == "" {
			return nil, fmt.Errorf("ibases.v8i:%d: ожидалось поле секции", line)
		}
		value = strings.TrimSpace(value)
		switch strings.ToLower(strings.TrimSpace(key)) {
		case "id":
			current.ID = value
		case "folder":
			current.Folder = value
		case "version":
			current.Version = value
		case "connect":
			if connected || !connection(&current, value) {
				return nil, fmt.Errorf("ibases.v8i:%d: неверное поле Connect", line)
			}
			connected = true
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if connected {
		entries = append(entries, current)
	}
	return entries, nil
}

// A semicolon inside a quoted value is data, not a field separator.
func connection(e *Entry, s string) bool {
	for s != "" {
		key, rest, ok := strings.Cut(s, "=")
		if !ok || strings.ContainsAny(key, `;"`) {
			return false
		}
		rest = strings.TrimSpace(rest)
		var value string
		if strings.HasPrefix(rest, `"`) {
			var b strings.Builder
			rest = rest[1:]
			for {
				part, tail, closed := strings.Cut(rest, `"`)
				if !closed {
					return false
				}
				b.WriteString(part)
				if !strings.HasPrefix(tail, `"`) {
					rest = strings.TrimSpace(tail)
					break
				}
				b.WriteByte('"')
				rest = tail[1:]
			}
			value = b.String()
			if rest != "" && rest[0] != ';' {
				return false
			}
			s = strings.TrimPrefix(rest, ";")
		} else {
			value, s, _ = strings.Cut(rest, ";")
			value = strings.TrimSpace(value)
		}
		switch strings.ToLower(strings.TrimSpace(key)) {
		case "file":
			e.File = value
		case "srvr":
			e.Server = value
		case "ref":
			e.Ref = value
		}
		s = strings.TrimSpace(s)
	}
	return true
}
