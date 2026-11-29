package presence

import (
	"encoding/csv"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
)

func parseDesktopExec(data []byte) (string, error) {
	for line := range strings.SplitSeq(string(data), "\n") {
		key, value, ok := strings.Cut(line, "=")
		if !ok || strings.TrimSpace(key) != "Exec" {
			continue
		}
		args, err := splitDesktopExec(strings.TrimSpace(value))
		if err != nil {
			return "", err
		}
		if len(args) == 0 {
			return "", errors.New("desktop entry has an empty Exec command")
		}
		if filepath.Base(args[0]) == "env" {
			args = skipDesktopEnv(args)
		}
		if len(args) == 0 {
			return "", errors.New("desktop entry has no executable")
		}
		return executableName(args[0]), nil
	}
	return "", errors.New("desktop entry has no Exec command")
}

func splitDesktopExec(command string) ([]string, error) {
	var args []string
	var word strings.Builder
	var quote rune
	runes := []rune(command)
	flush := func() {
		if word.Len() > 0 {
			args = append(args, word.String())
			word.Reset()
		}
	}
	for i := 0; i < len(runes); i++ {
		r := runes[i]
		if r == '\\' && quote != '\'' {
			if i+1 < len(runes) {
				i++
				switch runes[i] {
				case 's':
					word.WriteRune(' ')
				case 'n':
					word.WriteRune('\n')
				case 't':
					word.WriteRune('\t')
				default:
					word.WriteRune(runes[i])
				}
			} else {
				word.WriteRune(r)
			}
			continue
		}
		if quote != 0 {
			if r == quote {
				quote = 0
			} else {
				word.WriteRune(r)
			}
			continue
		}
		switch r {
		case '\'', '"':
			quote = r
		case ' ', '\t':
			flush()
		case '%':
			if i+1 < len(runes) {
				i++
				if runes[i] == '%' {
					word.WriteRune('%')
				}
			}
		default:
			word.WriteRune(r)
		}
	}
	if quote != 0 {
		return nil, errors.New("desktop entry has an unterminated Exec quote")
	}
	flush()
	return args, nil
}

func skipDesktopEnv(args []string) []string {
	for i := 1; i < len(args); i++ {
		arg := args[i]
		if arg == "-u" || arg == "--unset" {
			i++
			continue
		}
		if strings.HasPrefix(arg, "-") || strings.Contains(arg, "=") {
			continue
		}
		return args[i:]
	}
	return nil
}

func executableName(command string) string {
	command = strings.ReplaceAll(command, `\`, "/")
	return filepath.Base(command)
}

func windowsExecutableName(path string) (string, error) {
	path = strings.ReplaceAll(strings.Trim(strings.TrimSpace(path), `"`), `\`, "/")
	if _, name, found := strings.CutLast(path, "/"); found {
		path = name
	}
	ext := filepath.Ext(path)
	if !strings.EqualFold(ext, ".exe") && !strings.EqualFold(ext, ".com") {
		return "", fmt.Errorf("%q does not name a Windows executable", path)
	}
	return path, nil
}

func parseTasklist(data []byte) ([]string, error) {
	records, err := csv.NewReader(strings.NewReader(string(data))).ReadAll()
	if err != nil {
		return nil, fmt.Errorf("parse tasklist: %w", err)
	}
	names := make([]string, 0, len(records))
	for _, record := range records {
		if len(record) > 0 && strings.TrimSpace(record[0]) != "" {
			names = append(names, strings.TrimSpace(record[0]))
		}
	}
	return names, nil
}

func processNameMatches(names, needles []string) bool {
	for _, needle := range needles {
		needle = strings.ToLower(strings.TrimSpace(needle))
		if needle == "" {
			continue
		}
		for _, name := range names {
			if strings.Contains(strings.ToLower(name), needle) {
				return true
			}
		}
	}
	return false
}
