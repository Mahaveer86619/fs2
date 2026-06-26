package project

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// ParseDotEnv reads a .env file and returns a map of KEY→VALUE pairs.
// Supported syntax:
//
//	KEY=VALUE
//	KEY="quoted value"   — double-quoted; \" escape honored
//	KEY='value'          — single-quoted; no escape processing
//	export KEY=VALUE     — shell prefix stripped
//	# comment            — whole-line and inline on unquoted values
func ParseDotEnv(path string) (map[string]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("opening %s: %w", path, err)
	}
	defer f.Close()

	env := make(map[string]string)
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue // lines without '=' are silently skipped
		}
		k = strings.TrimSpace(k)
		if k == "" {
			continue
		}
		env[k] = dotenvUnquote(strings.TrimSpace(v))
	}
	return env, sc.Err()
}

// dotenvUnquote removes surrounding quotes and strips inline comments from a .env value.
func dotenvUnquote(s string) string {
	if len(s) >= 2 {
		if s[0] == '"' && s[len(s)-1] == '"' {
			return strings.ReplaceAll(s[1:len(s)-1], `\"`, `"`)
		}
		if s[0] == '\'' && s[len(s)-1] == '\'' {
			return s[1 : len(s)-1]
		}
	}
	// Unquoted: strip trailing inline comment.
	if idx := strings.Index(s, " #"); idx != -1 {
		s = strings.TrimSpace(s[:idx])
	}
	return s
}
