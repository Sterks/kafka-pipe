// Package confdiff flattens YAML connector configs and reports which keys
// changed between two versions. The API uses it to classify a config PATCH as
// hot-reloadable (live) or restart-requiring (structural).
package confdiff

import (
	"fmt"
	"sort"

	"github.com/pkg/errors"
	"gopkg.in/yaml.v3"
)

// Flatten decodes raw YAML into a map of ":"-joined key paths to stringified
// scalar values, matching the connector config key style (e.g. kafka:batch:size).
func Flatten(raw []byte) (map[string]string, error) {
	var root any
	if err := yaml.Unmarshal(raw, &root); err != nil {
		return nil, errors.Wrap(err, "parse yaml")
	}
	out := make(map[string]string)
	flatten("", root, out)
	return out, nil
}

func flatten(prefix string, node any, out map[string]string) {
	switch v := node.(type) {
	case map[string]any:
		for k, child := range v {
			flatten(join(prefix, k), child, out)
		}
	case map[any]any: // yaml.v3 may yield this for some shapes
		for k, child := range v {
			flatten(join(prefix, fmt.Sprint(k)), child, out)
		}
	default:
		// Scalars and sequences are leaf values; a sequence change counts as a
		// single key change, which is the right granularity for classification.
		out[prefix] = fmt.Sprint(v)
	}
}

func join(prefix, key string) string {
	if prefix == "" {
		return key
	}
	return prefix + ":" + key
}

// Changed returns the sorted set of key paths whose values differ between two
// config versions (added, removed or modified).
func Changed(oldRaw, newRaw []byte) ([]string, error) {
	a, err := Flatten(oldRaw)
	if err != nil {
		return nil, errors.Wrap(err, "flatten old config")
	}
	b, err := Flatten(newRaw)
	if err != nil {
		return nil, errors.Wrap(err, "flatten new config")
	}

	seen := make(map[string]struct{})
	var changed []string
	for k, av := range a {
		if bv, ok := b[k]; !ok || bv != av {
			changed = append(changed, k)
			seen[k] = struct{}{}
		}
	}
	for k := range b {
		if _, ok := a[k]; !ok {
			if _, dup := seen[k]; !dup {
				changed = append(changed, k)
			}
		}
	}
	sort.Strings(changed)
	return changed, nil
}
