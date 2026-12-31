package testing

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"html"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

const (
	keycloakRoot     = "../../../../"
	keycloakRedirect = "http://localhost:30001/callback"
)

func TestKeycloakIntegration(t *testing.T) {
	compose, err := os.ReadFile(keycloakRoot + "docker-compose.dev.yml")
	require.NoError(t, err)
	image := regexp.MustCompile(`quay\.io/keycloak/keycloak:\S+`).FindString(string(compose))
	require.NotEmpty(t, image, "docker-compose.dev.yml has no Keycloak image")
	for _, file := range []string{"thothix-realm.json", "dev/thothix-users-0.json", "dev/create-database.sql"} {
		require.FileExists(t, keycloakRoot+"keycloak/"+file)
	}

	cfg := DefaultTestContainerConfig()
	cfg.InitScripts = []string{keycloakRoot + "keycloak/dev/create-database.sql"}
	postgres := NewPostgresTestContainer(t, nil, cfg)
	postgresIP, err := postgres.Container.ContainerIP(postgres.Context)
	require.NoError(t, err)

	env := map[string]string{
		"KC_DB":                       "postgres",
		"KC_DB_URL_HOST":              postgresIP,
		"KC_DB_URL_DATABASE":          "keycloak",
		"KC_DB_USERNAME":              cfg.Username,
		"KC_DB_PASSWORD":              cfg.Password,
		"KC_BOOTSTRAP_ADMIN_USERNAME": "admin",
		"KC_BOOTSTRAP_ADMIN_PASSWORD": "admin",
	}
	keycloak, base := startKeycloak(t, image, env)

	t.Run("token per ruolo", func(t *testing.T) {
		for _, name := range []string{"admin", "manager", "user", "external"} {
			t.Run(name, func(t *testing.T) {
				token, claims := login(t, base, name, name)

				assert.Equal(t, base+"/realms/thothix", claims["iss"])
				assert.Equal(t, "thothix-api", claims["aud"])
				assert.Equal(t, "thothix-web", claims["azp"])
				assert.Equal(t, []any{"thothix-" + name}, claims["roles"])
				assert.Equal(t, map[string]any{"roles": []any{"thothix-" + name}}, claims["realm_access"])
				assert.NotContains(t, claims, "resource_access")
				assert.Equal(t, 300.0, lifespan(t, claims))
				assert.NotEmpty(t, claims["sub"])
				assert.NotEmpty(t, claims["name"])
				assert.NotEmpty(t, claims["email"])
				readAccount(t, base, token.AccessToken, http.StatusUnauthorized)

				console := signIn(t, base, "account-console", base+"/realms/thothix/account/", name, name)
				readAccount(t, base, console.AccessToken, http.StatusOK)
			})
		}
	})

	t.Run("offline_access rifiutato", func(t *testing.T) {
		client := &http.Client{
			Timeout:       30 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		}
		answer, err := client.Get(base + "/realms/thothix/protocol/openid-connect/auth?" + url.Values{
			"client_id":             {"thothix-web"},
			"redirect_uri":          {keycloakRedirect},
			"response_type":         {"code"},
			"scope":                 {"openid offline_access"},
			"code_challenge":        {strings.Repeat("a", 43)},
			"code_challenge_method": {"S256"},
		}.Encode())
		require.NoError(t, err)
		readBody(t, answer, http.StatusFound)
		location, err := answer.Location()
		require.NoError(t, err)

		assert.Equal(t, "invalid_scope", location.Query().Get("error"))
	})

	t.Run("refresh token monouso", func(t *testing.T) {
		token, _ := login(t, base, "user", "user")
		form := url.Values{
			"grant_type":    {"refresh_token"},
			"client_id":     {"thothix-web"},
			"refresh_token": {token.RefreshToken},
		}
		endpoint := base + "/realms/thothix/protocol/openid-connect/token"
		requestTokens(t, http.DefaultClient, endpoint, form)

		response, err := http.DefaultClient.PostForm(endpoint, form)
		require.NoError(t, err)
		readBody(t, response, http.StatusBadRequest)
	})

	t.Run("persistenza", func(t *testing.T) {
		token := adminToken(t, base)
		adminRequest(t, http.MethodPost, base+"/admin/realms/thothix/users", token, http.StatusCreated, map[string]any{
			"username":      "persisted",
			"enabled":       true,
			"email":         "persisted@thothix.local",
			"emailVerified": true,
			"firstName":     "Persisted",
			"lastName":      "User",
			"credentials":   []map[string]any{{"type": "password", "value": "persisted", "temporary": false}},
		})
		adminRequest(t, http.MethodPut, base+"/admin/realms/thothix", token, http.StatusNoContent, map[string]any{
			"accessTokenLifespan": 600,
		})
		require.NoError(t, keycloak.Terminate(context.Background()))

		_, restarted := startKeycloak(t, image, env)

		_, claims := login(t, restarted, "persisted", "persisted")

		assert.Equal(t, 600.0, lifespan(t, claims))
	})
}

func startKeycloak(t *testing.T, image string, env map[string]string) (testcontainers.Container, string) {
	t.Helper()
	ctx := context.Background()

	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{
			Image:        image,
			Cmd:          []string{"start-dev", "--import-realm"},
			Env:          env,
			ExposedPorts: []string{"8080/tcp"},
			Files: []testcontainers.ContainerFile{
				{
					HostFilePath:      keycloakRoot + "keycloak/thothix-realm.json",
					ContainerFilePath: "/opt/keycloak/data/import/thothix-realm.json",
					FileMode:          0o644,
				},
				{
					HostFilePath:      keycloakRoot + "keycloak/dev/thothix-users-0.json",
					ContainerFilePath: "/opt/keycloak/data/import/thothix-users-0.json",
					FileMode:          0o644,
				},
			},
			WaitingFor: wait.ForHTTP("/realms/thothix").WithPort("8080/tcp").WithStartupTimeout(4 * time.Minute),
		},
		Started: true,
	})
	if container != nil {
		t.Cleanup(func() { _ = container.Terminate(ctx) })
	}
	require.NoError(t, err)

	port, err := container.MappedPort(ctx, "8080/tcp")
	require.NoError(t, err)

	return container, "http://localhost:" + port.Port()
}

func login(t *testing.T, base, username, password string) (tokens, map[string]any) {
	t.Helper()

	token := signIn(t, base, "thothix-web", keycloakRedirect, username, password)
	parts := strings.Split(token.AccessToken, ".")
	require.Len(t, parts, 3)
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	require.NoError(t, err)
	var claims map[string]any
	require.NoError(t, json.Unmarshal(payload, &claims))

	return token, claims
}

func signIn(t *testing.T, base, clientID, redirect, username, password string) tokens {
	t.Helper()

	jar, err := cookiejar.New(nil)
	require.NoError(t, err)
	client := &http.Client{
		Jar:           jar,
		Timeout:       30 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}

	random := make([]byte, 32)
	_, err = rand.Read(random)
	require.NoError(t, err)
	verifier := base64.RawURLEncoding.EncodeToString(random)
	challenge := sha256.Sum256([]byte(verifier))
	oidc := base + "/realms/thothix/protocol/openid-connect"

	page, err := client.Get(oidc + "/auth?" + url.Values{
		"client_id":             {clientID},
		"redirect_uri":          {redirect},
		"response_type":         {"code"},
		"scope":                 {"openid"},
		"code_challenge":        {base64.RawURLEncoding.EncodeToString(challenge[:])},
		"code_challenge_method": {"S256"},
	}.Encode())
	require.NoError(t, err)
	body := readBody(t, page, http.StatusOK)
	action := regexp.MustCompile(`action="([^"]+)"`).FindStringSubmatch(body)
	require.NotNil(t, action, "no login form")

	answer, err := client.PostForm(html.UnescapeString(action[1]), url.Values{
		"username": {username},
		"password": {password},
	})
	require.NoError(t, err)
	readBody(t, answer, http.StatusFound)
	location, err := answer.Location()
	require.NoError(t, err)
	require.NotEmpty(t, location.Query().Get("code"), location.String())

	return requestTokens(t, client, oidc+"/token", url.Values{
		"grant_type":    {"authorization_code"},
		"client_id":     {clientID},
		"redirect_uri":  {redirect},
		"code":          {location.Query().Get("code")},
		"code_verifier": {verifier},
	})
}

func readAccount(t *testing.T, base, token string, status int) {
	t.Helper()

	request, err := http.NewRequest(http.MethodGet, base+"/realms/thothix/account", nil)
	require.NoError(t, err)
	request.Header.Set("Authorization", "Bearer "+token)
	request.Header.Set("Accept", "application/json")
	response, err := http.DefaultClient.Do(request)
	require.NoError(t, err)
	readBody(t, response, status)
}

func lifespan(t *testing.T, claims map[string]any) float64 {
	t.Helper()

	expires, ok := claims["exp"].(float64)
	require.True(t, ok, "no exp claim")
	issued, ok := claims["iat"].(float64)
	require.True(t, ok, "no iat claim")

	return expires - issued
}

func adminToken(t *testing.T, base string) string {
	t.Helper()

	return requestTokens(t, http.DefaultClient, base+"/realms/master/protocol/openid-connect/token", url.Values{
		"grant_type": {"password"},
		"client_id":  {"admin-cli"},
		"username":   {"admin"},
		"password":   {"admin"},
	}).AccessToken
}

type tokens struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

func requestTokens(t *testing.T, client *http.Client, endpoint string, form url.Values) tokens {
	t.Helper()

	response, err := client.PostForm(endpoint, form)
	require.NoError(t, err)
	var token tokens
	require.NoError(t, json.Unmarshal([]byte(readBody(t, response, http.StatusOK)), &token))
	require.NotEmpty(t, token.AccessToken)

	return token
}

func adminRequest(t *testing.T, method, endpoint, token string, status int, payload any) {
	t.Helper()

	body, err := json.Marshal(payload)
	require.NoError(t, err)
	request, err := http.NewRequest(method, endpoint, bytes.NewReader(body))
	require.NoError(t, err)
	request.Header.Set("Authorization", "Bearer "+token)
	request.Header.Set("Content-Type", "application/json")
	response, err := http.DefaultClient.Do(request)
	require.NoError(t, err)
	readBody(t, response, status)
}

func readBody(t *testing.T, response *http.Response, status int) string {
	t.Helper()
	defer func() { _ = response.Body.Close() }()

	body, err := io.ReadAll(response.Body)
	require.NoError(t, err)
	require.Equal(t, status, response.StatusCode, string(body))

	return string(body)
}
