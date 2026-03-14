package config

import (
	"fmt"
	"strings"
	"time"

	"github.com/go-viper/mapstructure/v2"
	"github.com/knadh/koanf/parsers/yaml"
	"github.com/knadh/koanf/providers/confmap"
	"github.com/knadh/koanf/providers/env"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
)

type Config struct {
	Server      ServerConfig      `koanf:"server"`
	Auth        AuthConfig        `koanf:"auth"`
	Compression CompressionConfig `koanf:"compression"`
	Dictionary  DictionaryConfig  `koanf:"dictionary"`
	Barcode     BarcodeConfig     `koanf:"barcode"`
	Logging     LoggingConfig     `koanf:"logging"`
}

type ServerConfig struct {
	Host         string        `koanf:"host"`
	Port         int           `koanf:"port"`
	ReadTimeout  time.Duration `koanf:"read_timeout"`
	WriteTimeout time.Duration `koanf:"write_timeout"`
	MaxBodySize  int64         `koanf:"max_body_size"`
}

type AuthConfig struct {
	Enabled bool     `koanf:"enabled"`
	Mode    string   `koanf:"mode"`
	APIKeys []string `koanf:"api_keys"`
}

type CompressionConfig struct {
	Default string `koanf:"default"`
}

type DictionaryConfig struct {
	Path string `koanf:"path"`
}

type BarcodeConfig struct {
	DefaultType   string `koanf:"default_type"`
	DefaultFormat string `koanf:"default_format"`
	MaxSize       int    `koanf:"max_size"`
}

type LoggingConfig struct {
	Level  string `koanf:"level"`
	Format string `koanf:"format"`
}

var defaults = map[string]any{
	"server.host":          "0.0.0.0",
	"server.port":          8080,
	"server.read_timeout":  "10s",
	"server.write_timeout": "30s",
	"server.max_body_size": int64(1 * 1024 * 1024), // 1MB
	"auth.enabled":         true,
	"auth.mode":            "apikey",
	"compression.default":  "zlib",
	"barcode.default_type":   "qrcode",
	"barcode.default_format": "png",
	"barcode.max_size":       2048,
	"logging.level":          "info",
	"logging.format":         "json",
}

func Load(path string) (*Config, error) {
	k := koanf.New(".")

	if err := k.Load(confmap.Provider(defaults, "."), nil); err != nil {
		return nil, fmt.Errorf("config: load defaults: %w", err)
	}

	if path != "" {
		if err := k.Load(file.Provider(path), yaml.Parser()); err != nil {
			return nil, fmt.Errorf("config: load file %q: %w", path, err)
		}
	}

	if err := k.Load(env.Provider("PACK2D_", ".", func(s string) string {
		// PACK2D_SERVER_PORT -> server.port
		s = strings.TrimPrefix(s, "PACK2D_")
		return strings.ReplaceAll(strings.ToLower(s), "_", ".")
	}), nil); err != nil {
		return nil, fmt.Errorf("config: load env: %w", err)
	}

	var cfg Config
	if err := k.UnmarshalWithConf("", &cfg, koanf.UnmarshalConf{
		DecoderConfig: &mapstructure.DecoderConfig{
			DecodeHook: mapstructure.ComposeDecodeHookFunc(
				mapstructure.StringToTimeDurationHookFunc(),
				mapstructure.StringToSliceHookFunc(","),
			),
			Result:           &cfg,
			WeaklyTypedInput: true,
		},
	}); err != nil {
		return nil, fmt.Errorf("config: unmarshal: %w", err)
	}

	return &cfg, nil
}
