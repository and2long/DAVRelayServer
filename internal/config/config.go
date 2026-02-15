package config

import (
	"errors"
	"flag"
	"os"
	"path"
	"strings"
	"time"
)

type Config struct {
	Listen       string
	Root         string
	Mount        string
	User         string
	Pass         string
	EnableDelete bool
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
}

func Load() (Config, error) {
	cfg := Config{}

	listenDef := envOr("WEBDAV_LISTEN", "0.0.0.0:5244")
	mountDef := envOr("WEBDAV_MOUNT", "/dav")
	readTimeoutDef := envOr("WEBDAV_READ_TIMEOUT", "30s")
	writeTimeoutDef := envOr("WEBDAV_WRITE_TIMEOUT", "300s")
	enableDeleteDef := envOr("WEBDAV_ENABLE_DELETE", "false")

	flag.StringVar(&cfg.Listen, "listen", listenDef, "listen address")
	flag.StringVar(&cfg.Root, "root", envOr("WEBDAV_ROOT", ""), "local root directory")
	flag.StringVar(&cfg.Mount, "mount", mountDef, "webdav mount path")
	flag.StringVar(&cfg.User, "user", envOr("WEBDAV_USER", ""), "basic auth username")
	flag.StringVar(&cfg.Pass, "pass", envOr("WEBDAV_PASS", ""), "basic auth password")
	flag.BoolVar(&cfg.EnableDelete, "enable-delete", parseBool(enableDeleteDef), "enable DELETE")
	flag.DurationVar(&cfg.ReadTimeout, "read-timeout", mustParseDuration(readTimeoutDef), "read timeout")
	flag.DurationVar(&cfg.WriteTimeout, "write-timeout", mustParseDuration(writeTimeoutDef), "write timeout")
	flag.Parse()

	cfg.Mount = normalizeMount(cfg.Mount)
	cfg.Root = strings.TrimSpace(cfg.Root)
	cfg.User = strings.TrimSpace(cfg.User)

	if cfg.Root == "" {
		return Config{}, errors.New("--root or WEBDAV_ROOT is required")
	}
	if cfg.User == "" {
		return Config{}, errors.New("--user or WEBDAV_USER is required")
	}
	if cfg.Pass == "" {
		return Config{}, errors.New("--pass or WEBDAV_PASS is required")
	}
	if cfg.Mount == "/" {
		return Config{}, errors.New("mount must not be /")
	}

	return cfg, nil
}

func normalizeMount(m string) string {
	m = strings.TrimSpace(m)
	if m == "" {
		return "/dav"
	}
	if !strings.HasPrefix(m, "/") {
		m = "/" + m
	}
	m = path.Clean(m)
	if m != "/" && strings.HasSuffix(m, "/") {
		m = strings.TrimSuffix(m, "/")
	}
	return m
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func parseBool(v string) bool {
	v = strings.ToLower(strings.TrimSpace(v))
	return v == "1" || v == "true" || v == "yes" || v == "on"
}

func mustParseDuration(v string) time.Duration {
	d, err := time.ParseDuration(v)
	if err != nil {
		return 0
	}
	return d
}
