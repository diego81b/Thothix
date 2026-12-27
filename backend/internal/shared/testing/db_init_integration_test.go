package testing

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInitScriptsIntegrationCreateExtensions(t *testing.T) {
	scripts, err := filepath.Glob("../../../../db-init/*.sh")
	require.NoError(t, err)
	require.NotEmpty(t, scripts)

	cfg := DefaultTestContainerConfig()
	cfg.Username = "thothix_app"
	cfg.Database = "thothix_init"
	cfg.InitScripts = scripts
	container := NewPostgresTestContainer(t, nil, cfg)

	var extensions []string
	require.NoError(t, container.DB.Raw("SELECT extname FROM pg_extension").Scan(&extensions).Error)

	assert.Subset(t, extensions, []string{"uuid-ossp", "pg_trgm", "unaccent"})
}
