package main

import (
	"context"
	"io"
	"net/http"
	_ "net/http/pprof"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/dgraph-io/badger/v4"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/rs/zerolog/pkgerrors"
	"gopkg.in/yaml.v3"

	_ "github.com/Sterks/kafka-pipe/connectors/ch"
	_ "github.com/Sterks/kafka-pipe/connectors/gp"
	_ "github.com/Sterks/kafka-pipe/connectors/pg"
	_ "github.com/Sterks/kafka-pipe/connectors/s3"
	"github.com/Sterks/kafka-pipe/internal/api"
	"github.com/Sterks/kafka-pipe/internal/badgerx"
	"github.com/Sterks/kafka-pipe/internal/core"
	"github.com/Sterks/kafka-pipe/internal/logbuf"
	"github.com/Sterks/kafka-pipe/internal/metrics"
	"github.com/Sterks/kafka-pipe/internal/registry"
	"github.com/Sterks/kafka-pipe/internal/supervisor"
	"github.com/Sterks/kafka-pipe/internal/validate"
	"github.com/Sterks/kafka-pipe/web"
)

const HealthAddr = ":8081"
const BadgerDir = "data"
const ShutdownTimeout = 30 * time.Second
const ConfigWatchInterval = 5 * time.Second

func main() {
	zerolog.ErrorStackMarshaler = pkgerrors.MarshalStack
	zerolog.TimeFieldFormat = time.RFC3339Nano
	if err := run(); err != nil {
		log.Fatal().Stack().Err(err).Str("version", core.Version).Msg("Start Kafka Pipe")
	}
}

// run dispatches between two modes:
//   - file argument  -> single-connector mode (legacy, backward compatible)
//   - dir argument   -> control-plane mode (supervise many connectors)
func run() error {
	if len(os.Args) < 2 {
		return errors.New("YAML config (file) or connector configs directory is required as argument")
	}
	arg := os.Args[1]

	if info, err := os.Stat(arg); err == nil && info.IsDir() {
		return runControlPlane(arg)
	}
	return runSingle(arg)
}

// ---- single-connector mode (legacy) ----

type PreConfig struct {
	Name  string `yaml:"name" validate:"required"`
	Class string `yaml:"class" validate:"required"`
	Log   struct {
		Pretty bool          `yaml:"pretty"`
		Level  zerolog.Level `yaml:"level"`
	} `yaml:"log"`
}

func (c *PreConfig) Parse(src []byte) error {
	if err := yaml.Unmarshal(src, c); err != nil {
		return errors.Wrap(err, "decode config class")
	}
	return validate.Struct(c)
}

func runSingle(path string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return errors.Wrap(err, "open config")
	}

	var cfg PreConfig
	if err := cfg.Parse(raw); err != nil {
		return err
	}
	setupLogger(cfg.Log.Pretty, cfg.Log.Level, nil)

	db, err := openBadger()
	if err != nil {
		return err
	}
	go badgerGc(db)

	conn, err := registry.Get(cfg.Class, registry.Config{Raw: raw, Storage: db})
	if err != nil {
		return err
	}

	go serveHTTP(nil)

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	log.Info().
		Str("name", cfg.Name).
		Str("class", cfg.Class).
		Str("version", core.Version).
		Msg("Run connector")
	if err := conn.Run(ctx); err != nil {
		return err
	}
	log.Info().Msg("Connector stopped")
	return db.Close()
}

// ---- control-plane mode ----

func runControlPlane(dir string) error {
	logs := logbuf.New(2000)
	setupLogger(true, zerolog.InfoLevel, logs)

	db, err := openBadger()
	if err != nil {
		return err
	}
	go badgerGc(db)

	reg := metrics.NewRegistry()
	sup := supervisor.New()
	mgr := supervisor.NewManager(sup, dir, db, reg)
	if err := mgr.LoadAll(); err != nil {
		return err
	}

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	go serveHTTP(api.New(ctx, mgr, reg, logs))

	log.Info().
		Str("dir", dir).
		Int("connectors", len(sup.Snapshot())).
		Str("version", core.Version).
		Msg("Run control-plane")
	mgr.StartAll(ctx)
	go mgr.Watch(ctx, ConfigWatchInterval)

	<-ctx.Done()
	log.Info().Msg("Control-plane: shutting down")
	sup.Shutdown(ShutdownTimeout)
	return db.Close()
}

// ---- shared helpers ----

// setupLogger configures the global logger. When extra is non-nil (control-plane
// mode) structured JSON is teed into it (the in-memory log buffer) in addition
// to stdout, which may be pretty-printed.
func setupLogger(pretty bool, level zerolog.Level, extra io.Writer) {
	var base io.Writer = os.Stdout
	if pretty {
		base = zerolog.ConsoleWriter{Out: os.Stdout, TimeFormat: time.RFC3339Nano}
	}
	var w zerolog.LevelWriter
	if extra != nil {
		w = zerolog.MultiLevelWriter(base, extra)
	} else {
		w = zerolog.MultiLevelWriter(base)
	}
	log.Logger = zerolog.New(w).Level(level).With().Timestamp().Logger()
}

func openBadger() (*badger.DB, error) {
	db, err := badger.Open(badger.
		DefaultOptions(BadgerDir).
		WithSyncWrites(true).
		WithLogger(new(badgerx.Logger)))
	if err != nil {
		return nil, errors.Wrapf(err, "open Badger %q", BadgerDir)
	}
	return db, nil
}

func badgerGc(db *badger.DB) {
	for range time.Tick(10 * time.Minute) {
		if err := db.RunValueLogGC(0.5); err != nil && !errors.Is(err, badger.ErrNoRewrite) {
			log.Error().Stack().Err(err).Msg("Badger: Value GC")
		}
	}
}

// serveHTTP serves /health, pprof and, in control-plane mode, the full API
// (REST + SSE). srv is nil in single-connector mode.
func serveHTTP(srv *api.Server) {
	mux := http.DefaultServeMux // carries pprof handlers via blank import
	mux.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, "OK")
	})
	if srv != nil {
		srv.Register(mux)
		if h, ok := web.Handler(); ok {
			mux.Handle("/", h) // SPA fallback; specific routes above take precedence
		} else {
			log.Warn().Msg("Web UI not embedded (run 'make web-build')")
		}
	}
	if err := http.ListenAndServe(HealthAddr, mux); err != nil {
		panic(err)
	}
}
