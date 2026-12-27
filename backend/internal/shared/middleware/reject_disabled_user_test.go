package middleware_test

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	chatDomain "thothix-backend/internal/chat/domain"
	"thothix-backend/internal/config"
	messageDomain "thothix-backend/internal/message/domain"
	projectDomain "thothix-backend/internal/project/domain"
	"thothix-backend/internal/shared/middleware"
	sharedModels "thothix-backend/internal/shared/models"
	"thothix-backend/internal/shared/router"
	sharedTesting "thothix-backend/internal/shared/testing"
	userDomain "thothix-backend/internal/users/domain"
)

const forbiddenBody = `{"success":false,"error":"forbidden","message":"User is disabled"}`

var webhookKey = []byte("test-only-webhook-key")

func newRouter(db *gorm.DB) *gin.Engine {
	gin.SetMode(gin.TestMode)
	return router.Setup(db, &config.Config{
		Environment:        "test",
		ClerkSecretKey:     "test-only",
		ClerkWebhookSecret: base64.StdEncoding.EncodeToString(webhookKey),
	})
}

func createUser(t *testing.T, db *gorm.DB, clerkID, email string, disabled bool) userDomain.User {
	t.Helper()
	user := userDomain.User{ClerkID: &clerkID, Email: email, Name: clerkID}
	if disabled {
		now := time.Now()
		user.DisabledAt = &now
	}
	require.NoError(t, db.Create(&user).Error)
	return user
}

func signIn(t *testing.T, emails map[string]string) func(subject string) string {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	kid := uuid.NewString()
	middleware.ServeFakeClerk(t, &key.PublicKey, emails, kid)
	return func(subject string) string {
		return middleware.SignClerkToken(t, kid, subject, key, time.Now().Add(time.Hour))
	}
}

func serve(handler http.Handler, request *http.Request) *httptest.ResponseRecorder {
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}

func call(handler http.Handler, method, target, authorization string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, target, nil)
	request.Header.Set("Authorization", authorization)
	return serve(handler, request)
}

func TestRejectDisabledUser(t *testing.T) {
	container := sharedTesting.NewPostgresTestContainer(t, []interface{}{
		&userDomain.User{},
		&sharedModels.UserRole{},
		&projectDomain.Project{},
		&chatDomain.Channel{},
		&messageDomain.Message{},
	})
	cases := map[string]func(t *testing.T, db *gorm.DB){
		"protected routes":     checkProtectedRoutes,
		"after Clerk deletion": checkAfterClerkDeletion,
	}
	for name, check := range cases {
		t.Run(name, func(t *testing.T) {
			container.WithTransaction(func(db *gorm.DB) { check(t, db) })
		})
	}
	t.Run("unreadable status", func(t *testing.T) { checkUnreadableStatus(t, container.DB) })
}

func checkProtectedRoutes(t *testing.T, db *gorm.DB) {
	createUser(t, db, "user_disabled", "disabled@example.com", true)
	createUser(t, db, "user_active", "active@example.com", false)
	token := signIn(t, map[string]string{
		"user_disabled": "disabled@example.com",
		"user_new":      "Disabled@Example.com",
	})
	engine := newRouter(db)

	t.Run("current user", func(t *testing.T) {
		response := call(engine, http.MethodGet, "/api/v1/auth/me", token("user_active"))

		assert.Equal(t, http.StatusOK, response.Code)
		assert.Contains(t, response.Body.String(), `"email":"active@example.com"`)
	})

	cases := []struct {
		name    string
		method  string
		target  string
		subject string
		status  int
	}{
		{"disabled on sync", http.MethodPost, "/api/v1/auth/sync", "user_disabled", http.StatusForbidden},
		{"disabled on users", http.MethodGet, "/api/v1/users", "user_disabled", http.StatusForbidden},
		{"active", http.MethodGet, "/api/v1/users", "user_active", http.StatusOK},
		{"unknown", http.MethodGet, "/api/v1/users", "user_unknown", http.StatusOK},
		{"new ID with a disabled email", http.MethodPost, "/api/v1/auth/sync", "user_new", http.StatusForbidden},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			response := call(engine, tc.method, tc.target, token(tc.subject))

			assert.Equal(t, tc.status, response.Code)
			if tc.status == http.StatusForbidden {
				assert.JSONEq(t, forbiddenBody, response.Body.String())
			}
		})
	}
}

func checkAfterClerkDeletion(t *testing.T, db *gorm.DB) {
	user := createUser(t, db, "user_leaving", "leaving@example.com", false)
	message := messageDomain.Message{SenderID: user.ID, Content: "kept"}
	require.NoError(t, db.Create(&message).Error)
	token := signIn(t, nil)
	engine := newRouter(db)
	payload := fmt.Sprintf(`{"type":"user.deleted","timestamp":%d,"data":{"id":"user_leaving"}}`, time.Now().Unix())

	for range 2 {
		request, _ := middleware.NewSignedWebhookRequest("/api/v1/auth/webhooks/clerk", webhookKey, payload)
		assert.Equal(t, http.StatusOK, serve(engine, request).Code)
	}

	response := call(engine, http.MethodGet, "/api/v1/users", token("user_leaving"))
	assert.Equal(t, http.StatusForbidden, response.Code)
	assert.NoError(t, db.First(&messageDomain.Message{}, "id = ? AND sender_id = ?", message.ID, user.ID).Error)
}

func checkUnreadableStatus(t *testing.T, db *gorm.DB) {
	broken := db.Begin()
	require.NoError(t, broken.Rollback().Error)
	token := signIn(t, nil)

	response := call(newRouter(broken), http.MethodGet, "/api/v1/users", token("user_any"))

	assert.Equal(t, http.StatusInternalServerError, response.Code)
	assert.JSONEq(t, `{"success":false,"error":"internal_server_error","message":"Failed to verify user status"}`, response.Body.String())
}
