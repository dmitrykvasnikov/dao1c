package dump

import (
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"
)

type CallCandidate struct {
	Path             string
	Line             int
	Receiver, Method string
}

type callToken struct {
	text string
	line int
}

// Calls reports lexical candidates, not resolved module references.
func Calls(dir, path string, first, last int) ([]CallCandidate, error) {
	if err := checkSource(dir, path, first, last); err != nil {
		return nil, err
	}
	const limit = 1000
	var calls []CallCandidate
	// Keep the preceding token too: don't report the tail of A.B.C(.
	var prev [4]callToken
	err := scanBSL(dir, path, last, func(n int, line string) {
		if len(calls) > limit {
			return
		}
		callTokens(line, func(s string) {
			if len(calls) > limit {
				return
			}
			if s == "(" && prev[2].text == "." && prev[0].text != "." && prev[1].line >= first &&
				identifier.MatchString(prev[1].text) && identifier.MatchString(prev[3].text) {
				calls = append(calls, CallCandidate{path, prev[1].line, prev[1].text, prev[3].text})
			}
			copy(prev[:], prev[1:])
			prev[3] = callToken{s, n}
		})
	})
	if err != nil {
		return nil, err
	}
	if len(calls) > limit {
		return nil, errors.New("больше 1000 кандидатов, сократите диапазон строк")
	}
	return calls, nil
}

// Each continuation line starts with | instead of an opening quote.
// A literal is a barrier: never join identifiers across it.
func callTokens(line string, emit func(string)) {
	line = strings.TrimLeftFunc(line, unicode.IsSpace)
	if strings.HasPrefix(line, "|") {
		line = `"` + line[1:]
	}
	for len(line) > 0 {
		switch {
		case strings.HasPrefix(line, "//"):
			return
		case line[0] == '"' || line[0] == '\'':
			quote := line[0]
			line = line[1:]
			emit("")
			for {
				end := strings.IndexByte(line, quote)
				if end < 0 {
					return
				}
				line = line[end+1:]
				if len(line) == 0 || line[0] != quote {
					break
				}
				line = line[1:]
			}
		default:
			i := strings.IndexFunc(line, func(r rune) bool { return r != '_' && !unicode.IsLetter(r) && !unicode.IsDigit(r) })
			if i < 0 {
				emit(line)
				return
			}
			if i == 0 {
				_, i = utf8.DecodeRuneInString(line)
			}
			emit(line[:i])
			line = line[i:]
		}
		line = strings.TrimLeftFunc(line, unicode.IsSpace)
	}
}
