package config_test

import (
	"os"
	"testing"
	"time"

	"github.com/gemineo/pack2d-api/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoad_Defaults(t *testing.T) {
	cfg, err := config.Load("")
	require.NoError(t, err)

	assert.Equal(t, "0.0.0.0", cfg.Server.Host)
	assert.Equal(t, 8080, cfg.Server.Port)
	assert.Equal(t, 10*time.Second, cfg.Server.ReadTimeout)
	assert.Equal(t, 30*time.Second, cfg.Server.WriteTimeout)
	assert.Equal(t, int64(1*1024*1024), cfg.Server.MaxBodySize)

	assert.True(t, cfg.Auth.Enabled)
	assert.Equal(t, "apikey", cfg.Auth.Mode)

	assert.Equal(t, "zlib", cfg.Compression.Default)

	assert.Equal(t, "qrcode", cfg.Barcode.DefaultType)
	assert.Equal(t, "png", cfg.Barcode.DefaultFormat)
	assert.Equal(t, 2048, cfg.Barcode.MaxSize)

	assert.Equal(t, "info", cfg.Logging.Level)
	assert.Equal(t, "json", cfg.Logging.Format)
}

func TestLoad_EnvOverride(t *testing.T) {
	t.Setenv("PACK2D_SERVER_PORT", "9090")
	t.Setenv("PACK2D_AUTH_ENABLED", "false")
	t.Setenv("PACK2D_LOGGING_LEVEL", "debug")

	cfg, err := config.Load("")
	require.NoError(t, err)

	assert.Equal(t, 9090, cfg.Server.Port)
	assert.False(t, cfg.Auth.Enabled)
	assert.Equal(t, "debug", cfg.Logging.Level)
}

func TestLoad_FileNotFound(t *testing.T) {
	_, err := config.Load("/nonexistent/path/config.yaml")
	assert.Error(t, err)
}

func TestLoad_ValidYAMLFile(t *testing.T) {
	f, err := os.CreateTemp(t.TempDir(), "config-*.yaml")
	require.NoError(t, err)

	_, err = f.WriteString(`
server:
  port: 7777
  host: "127.0.0.1"
logging:
  level: "warn"
`)
	require.NoError(t, err)
	require.NoError(t, f.Close())

	cfg, err := config.Load(f.Name())
	require.NoError(t, err)

	assert.Equal(t, 7777, cfg.Server.Port)
	assert.Equal(t, "127.0.0.1", cfg.Server.Host)
	assert.Equal(t, "warn", cfg.Logging.Level)
	// Defaults still apply for unset fields
	assert.Equal(t, "zlib", cfg.Compression.Default)
}
