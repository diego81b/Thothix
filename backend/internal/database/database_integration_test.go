package database_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"thothix-backend/internal/database"
	testhelpers "thothix-backend/internal/shared/testing"
	userDomain "thothix-backend/internal/users/domain"
)

func publicTables(t *testing.T, db *gorm.DB) []string {
	t.Helper()
	var tables []string
	require.NoError(t, db.Raw(`SELECT table_name FROM information_schema.tables
		WHERE table_schema = 'public' AND table_type = 'BASE TABLE'`).Scan(&tables).Error)
	return tables
}

func TestMigrateIntegrationCreatesSchemaAndKeepsData(t *testing.T) {
	db := testhelpers.NewPostgresTestContainer(t, nil).DB

	require.NoError(t, database.Migrate(db))

	tables := []string{
		"users",
		"user_roles",
		"projects",
		"project_members",
		"channels",
		"channel_members",
		"messages",
		"files",
	}
	assert.ElementsMatch(t, tables, publicTables(t, db))
	var complete []string
	require.NoError(t, db.Raw(`SELECT table_name FROM information_schema.columns
		WHERE table_schema = 'public' AND column_name IN ('id', 'created_at', 'updated_at')
		GROUP BY table_name HAVING COUNT(*) = 3`).Scan(&complete).Error)
	assert.ElementsMatch(t, tables, complete)

	user := userDomain.User{Email: "member@example.com", Name: "Member"}
	require.NoError(t, db.Create(&user).Error)

	require.NoError(t, database.Migrate(db))

	var stored userDomain.User
	require.NoError(t, db.First(&stored, "id = ?", user.ID).Error)
	assert.Equal(t, "member@example.com", stored.Email)
}

func TestMigrateIntegrationLeavesNoTablesOnFailure(t *testing.T) {
	db := testhelpers.NewPostgresTestContainer(t, nil).DB
	require.NoError(t, db.Exec(`CREATE FUNCTION refuse_eighth_table() RETURNS event_trigger LANGUAGE plpgsql AS $$
		BEGIN
			IF (SELECT count(*) FROM pg_tables WHERE schemaname = 'public') >= 8 THEN
				RAISE EXCEPTION 'eighth table refused';
			END IF;
		END $$`).Error)
	require.NoError(t, db.Exec(`CREATE EVENT TRIGGER refuse_eighth_table ON ddl_command_end
		WHEN TAG IN ('CREATE TABLE') EXECUTE FUNCTION refuse_eighth_table()`).Error)

	assert.ErrorContains(t, database.Migrate(db), "eighth table refused")

	assert.Empty(t, publicTables(t, db))
}
