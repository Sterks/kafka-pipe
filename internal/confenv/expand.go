// Package confenv expands ${VAR} references in connector configs so secrets and
// environment-specific values live in env vars, not in the YAML files.
package confenv

import (
	"os"
	"regexp"
	"strings"
)

// ${NAME}, ${NAME:-default} (default if unset OR empty), ${NAME-default} (default if unset).
var ref = regexp.MustCompile(`\$\{([A-Za-z_][A-Za-z0-9_]*)((?::-|-)[^}]*)?\}`)

// Expand replaces ${VAR} references using the process environment. Unset vars
// without a default expand to empty.
func Expand(raw []byte) []byte {
	out := ref.ReplaceAllStringFunc(string(raw), func(s string) string {
		g := ref.FindStringSubmatch(s)
		name, mod := g[1], g[2]
		val, ok := os.LookupEnv(name)

		switch {
		case strings.HasPrefix(mod, ":-"): // default if unset or empty
			if ok && val != "" {
				return val
			}
			return mod[2:]
		case strings.HasPrefix(mod, "-"): // default if unset
			if ok {
				return val
			}
			return mod[1:]
		default:
			return val
		}
	})
	return []byte(out)
}
