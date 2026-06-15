package supervisor

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/dgraph-io/badger/v4"
	"github.com/pkg/errors"

	"github.com/Sterks/kafka-pipe/internal/metrics"
)

// preConfig is the shared header every connector config carries.
type preConfig struct {
	Name  string `yaml:"name"`
	Class string `yaml:"class"`
}

// Load registers every *.yaml connector config in dir with the supervisor.
// It is a thin wrapper over Manager.LoadAll for callers that don't need runtime
// create/delete/watch.
func Load(s *Supervisor, dir string, db *badger.DB, reg *metrics.Registry) error {
	return NewManager(s, dir, db, reg).LoadAll()
}

func configFiles(dir string) ([]string, error) {
	info, err := os.Stat(dir)
	if err != nil {
		return nil, errors.Wrapf(err, "stat config dir %q", dir)
	}
	if !info.IsDir() {
		return nil, errors.Errorf("%q is not a directory", dir)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, errors.Wrapf(err, "read config dir %q", dir)
	}

	var files []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		switch strings.ToLower(filepath.Ext(e.Name())) {
		case ".yaml", ".yml":
			files = append(files, filepath.Join(dir, e.Name()))
		}
	}
	sort.Strings(files)
	return files, nil
}
