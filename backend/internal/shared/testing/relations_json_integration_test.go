package testing

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	chatDomain "thothix-backend/internal/chat/domain"
	messageDomain "thothix-backend/internal/message/domain"
	projectDomain "thothix-backend/internal/project/domain"
	sharedModels "thothix-backend/internal/shared/models"
	userDomain "thothix-backend/internal/users/domain"
)

func TestSchemaIntegrationRelationsStayOutOfJSON(t *testing.T) {
	user := &userDomain.User{Email: "member@example.com"}
	project := &projectDomain.Project{Name: "Project"}
	channel := &chatDomain.Channel{Name: "general"}
	message := &messageDomain.Message{Content: "hello"}
	now := time.Now()

	cases := map[string]struct{ bare, loaded interface{} }{
		"Message": {
			messageDomain.Message{},
			messageDomain.Message{Sender: user, Channel: channel, Receiver: user},
		},
		"File": {
			messageDomain.File{},
			messageDomain.File{Message: message, Project: project},
		},
		"Channel": {
			chatDomain.Channel{},
			chatDomain.Channel{Project: project},
		},
		"ChannelMember": {
			chatDomain.ChannelMember{},
			chatDomain.ChannelMember{Channel: channel, User: user},
		},
		"ProjectMember": {
			projectDomain.ProjectMember{},
			projectDomain.ProjectMember{User: user, Project: project},
		},
		"User": {
			userDomain.User{},
			userDomain.User{DisabledAt: &now, Roles: []sharedModels.UserRole{{}}},
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			bare, err := json.Marshal(tc.bare)
			require.NoError(t, err)
			loaded, err := json.Marshal(tc.loaded)
			require.NoError(t, err)

			assert.JSONEq(t, string(bare), string(loaded))
		})
	}
}
