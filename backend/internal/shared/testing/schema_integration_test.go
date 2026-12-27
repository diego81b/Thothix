package testing

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	chatDomain "thothix-backend/internal/chat/domain"
	messageDomain "thothix-backend/internal/message/domain"
	projectDomain "thothix-backend/internal/project/domain"
	sharedModels "thothix-backend/internal/shared/models"
	userDomain "thothix-backend/internal/users/domain"
)

func schemaModels() []interface{} {
	return []interface{}{
		&userDomain.User{},
		&projectDomain.Project{},
		&projectDomain.ProjectMember{},
		&chatDomain.Channel{},
		&chatDomain.ChannelMember{},
		&messageDomain.Message{},
		&messageDomain.File{},
		&sharedModels.UserRole{},
	}
}

func createUserAndProject(t *testing.T, db *gorm.DB) (userDomain.User, projectDomain.Project) {
	t.Helper()
	user := userDomain.User{Email: "member@example.com", Name: "Member"}
	require.NoError(t, db.Create(&user).Error)
	project := projectDomain.Project{Name: "Project"}
	require.NoError(t, db.Create(&project).Error)
	return user, project
}

func TestSchemaIntegration(t *testing.T) {
	container := NewPostgresTestContainer(t, schemaModels())
	cases := map[string]func(t *testing.T, db *gorm.DB){
		"references":                   checkReferences,
		"duplicate project membership": checkDuplicateProjectMembership,
		"duplicate channel membership": checkDuplicateChannelMembership,
		"project with members is kept": checkProjectDeleteRefused,
		"channel without a project":    checkChannelWithoutProject,
	}
	for name, check := range cases {
		t.Run(name, func(t *testing.T) {
			container.WithTransaction(func(db *gorm.DB) { check(t, db) })
		})
	}
}

func checkReferences(t *testing.T, db *gorm.DB) {
	var uuidColumns []string
	require.NoError(t, db.Raw(`SELECT table_name || '.' || column_name FROM information_schema.columns
		WHERE table_schema = 'public' AND data_type = 'uuid' AND column_name <> 'id'`).Scan(&uuidColumns).Error)

	var foreignKeys []string
	require.NoError(t, db.Raw(`SELECT c.conrelid::regclass::text || '.' || a.attname || ' ' || c.confrelid::regclass::text || ' ' || c.confdeltype::text
		FROM pg_constraint c
		JOIN pg_attribute a ON a.attrelid = c.conrelid AND a.attnum = c.conkey[1]
		WHERE c.contype = 'f'`).Scan(&foreignKeys).Error)

	assert.ElementsMatch(t, []string{
		"project_members.user_id",
		"project_members.project_id",
		"channels.project_id",
		"channel_members.channel_id",
		"channel_members.user_id",
		"messages.sender_id",
		"messages.channel_id",
		"messages.receiver_id",
		"files.message_id",
		"files.project_id",
		"user_roles.user_id",
		"user_roles.resource_id",
	}, uuidColumns)
	assert.ElementsMatch(t, []string{
		"project_members.user_id users r",
		"project_members.project_id projects r",
		"channels.project_id projects r",
		"channel_members.channel_id channels r",
		"channel_members.user_id users r",
		"messages.sender_id users r",
		"messages.channel_id channels r",
		"messages.receiver_id users r",
		"files.message_id messages r",
		"files.project_id projects r",
		"user_roles.user_id users r",
	}, foreignKeys)
	assert.NoError(t, db.AutoMigrate(schemaModels()...))
}

func createOtherUser(t *testing.T, db *gorm.DB) userDomain.User {
	t.Helper()
	other := userDomain.User{Email: "other@example.com", Name: "Other"}
	require.NoError(t, db.Create(&other).Error)
	return other
}

func checkDuplicateProjectMembership(t *testing.T, db *gorm.DB) {
	user, project := createUserAndProject(t, db)
	other := createOtherUser(t, db)
	second := projectDomain.Project{Name: "Second"}
	require.NoError(t, db.Create(&second).Error)
	join := func(userID, projectID string) error {
		return db.Create(&projectDomain.ProjectMember{UserID: userID, ProjectID: projectID}).Error
	}
	require.NoError(t, join(user.ID, project.ID))
	require.NoError(t, join(user.ID, second.ID))
	require.NoError(t, join(other.ID, project.ID))

	assert.ErrorContains(t, join(user.ID, project.ID), "SQLSTATE 23505")
}

func checkDuplicateChannelMembership(t *testing.T, db *gorm.DB) {
	user, project := createUserAndProject(t, db)
	other := createOtherUser(t, db)
	channel := chatDomain.Channel{Name: "general", ProjectID: project.ID}
	require.NoError(t, db.Create(&channel).Error)
	second := chatDomain.Channel{Name: "random", ProjectID: project.ID}
	require.NoError(t, db.Create(&second).Error)
	join := func(userID, channelID string) error {
		return db.Create(&chatDomain.ChannelMember{UserID: userID, ChannelID: channelID}).Error
	}
	require.NoError(t, join(user.ID, channel.ID))
	require.NoError(t, join(user.ID, second.ID))
	require.NoError(t, join(other.ID, channel.ID))

	assert.ErrorContains(t, join(user.ID, channel.ID), "SQLSTATE 23505")
}

func checkProjectDeleteRefused(t *testing.T, db *gorm.DB) {
	user, project := createUserAndProject(t, db)
	require.NoError(t, db.Create(&projectDomain.ProjectMember{UserID: user.ID, ProjectID: project.ID}).Error)

	assert.ErrorContains(t, db.Delete(&project).Error, "SQLSTATE 23503")
}

func checkChannelWithoutProject(t *testing.T, db *gorm.DB) {
	channel := chatDomain.Channel{Name: "lobby"}
	require.NoError(t, db.Create(&channel).Error)

	var stored chatDomain.Channel
	require.NoError(t, db.First(&stored, "id = ? AND project_id IS NULL", channel.ID).Error)
	assert.Empty(t, stored.ProjectID)
}
