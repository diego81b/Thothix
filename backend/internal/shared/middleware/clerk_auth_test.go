package middleware

import (
	"crypto"
	"crypto/hmac"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/clerk/clerk-sdk-go/v2"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestClerkAuthSDKRunsRouteOnlyForVerifiedTokens(t *testing.T) {
	gin.SetMode(gin.TestMode)

	signingKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	foreignKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	run := uuid.NewString()
	validKid, forgedKid, expiredKid, unknownKid := run+"-valid", run+"-forged", run+"-expired", run+"-unknown"

	var keys []map[string]string
	exponent := binary.BigEndian.AppendUint32(nil, uint32(signingKey.E))[1:]
	for _, kid := range []string{validKid, forgedKid, expiredKid} {
		keys = append(keys, map[string]string{
			"kty": "RSA",
			"use": "sig",
			"alg": "RS256",
			"kid": kid,
			"n":   base64.RawURLEncoding.EncodeToString(signingKey.N.Bytes()),
			"e":   base64.RawURLEncoding.EncodeToString(exponent),
		})
	}

	fakeClerk := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/jwks") {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"errors":[]}`))
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"keys": keys})
	}))
	t.Cleanup(fakeClerk.Close)

	middleware := ClerkAuthSDK("test-only")
	previousBackend := clerk.GetBackend()
	clerk.SetBackend(clerk.NewBackend(&clerk.BackendConfig{URL: clerk.String(fakeClerk.URL)}))
	t.Cleanup(func() { clerk.SetBackend(previousBackend) })

	bearer := func(kid string, key *rsa.PrivateKey, expiry time.Time) string {
		header := map[string]string{"alg": "RS256", "typ": "JWT"}
		if kid != "" {
			header["kid"] = kid
		}
		encode := func(part any) string {
			raw, err := json.Marshal(part)
			require.NoError(t, err)
			return base64.RawURLEncoding.EncodeToString(raw)
		}
		unsigned := encode(header) + "." + encode(map[string]any{
			"iss": "https://clerk.example.test",
			"sub": "user_test",
			"sid": "sess_test",
			"iat": time.Now().Add(-2 * time.Hour).Unix(),
			"exp": expiry.Unix(),
		})
		digest := sha256.Sum256([]byte(unsigned))
		signature, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, digest[:])
		require.NoError(t, err)
		return "Bearer " + unsigned + "." + base64.RawURLEncoding.EncodeToString(signature)
	}

	later, earlier := time.Now().Add(time.Hour), time.Now().Add(-time.Hour)
	rejected := `{"error":"Invalid or expired token"}`
	noClaims := `{"error":"No valid session claims found"}`

	cases := []struct {
		name          string
		authorization string
		status        int
		body          string
	}{
		{"no kid", bearer("", signingKey, later), http.StatusUnauthorized, rejected},
		{"unknown kid", bearer(unknownKid, signingKey, later), http.StatusUnauthorized, rejected},
		{"wrong signature", bearer(forgedKid, foreignKey, later), http.StatusUnauthorized, rejected},
		{"expired", bearer(expiredKid, signingKey, earlier), http.StatusUnauthorized, rejected},
		{"no token", "", http.StatusUnauthorized, noClaims},
		{"unreadable token", "Bearer not-a-jwt", http.StatusUnauthorized, noClaims},
		{"valid token", bearer(validKid, signingKey, later), http.StatusOK, "user_test"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ran := false
			router := gin.New()
			router.GET("/protected", middleware, func(c *gin.Context) {
				ran = true
				c.String(http.StatusOK, c.GetString("clerk_user_id"))
			})

			request := httptest.NewRequest(http.MethodGet, "/protected", nil)
			if tc.authorization != "" {
				request.Header.Set("Authorization", tc.authorization)
			}
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)

			assert.Equal(t, tc.status, response.Code)
			assert.Equal(t, tc.body, response.Body.String())
			assert.Equal(t, tc.status == http.StatusOK, ran)
		})
	}
}

func TestClerkWebhookHandlerRejectsUnconfiguredSecret(t *testing.T) {
	gin.SetMode(gin.TestMode)

	signingKey := []byte("test-only-webhook-key")
	cases := []struct {
		name   string
		secret string
		key    []byte
		status int
		body   string
	}{
		{"no secret, signed with an empty key", "", nil, http.StatusUnauthorized, `{"error":"Invalid webhook signature"}`},
		{"configured secret, correct signature", base64.StdEncoding.EncodeToString(signingKey), signingKey, http.StatusOK, "handled"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			payload := fmt.Sprintf(`{"type":"session.created","timestamp":%d}`, time.Now().Unix())
			response, ran, _ := serveSignedWebhook(tc.secret, tc.key, payload)

			assert.Equal(t, tc.status, response.Code)
			assert.Equal(t, tc.body, response.Body.String())
			assert.Equal(t, tc.status == http.StatusOK, ran)
		})
	}
}

func TestClerkWebhookHandlerCapsBodyAtOneMegabyte(t *testing.T) {
	gin.SetMode(gin.TestMode)

	signingKey := []byte("test-only-webhook-key")
	secret := base64.StdEncoding.EncodeToString(signingKey)
	cases := []struct {
		name   string
		size   int
		status int
	}{
		{"at the limit", 1 << 20, http.StatusOK},
		{"one byte over", 1<<20 + 1, http.StatusBadRequest},
		{"far over", 4 << 20, http.StatusBadRequest},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			event := fmt.Sprintf(`{"type":"session.created","timestamp":%d}`, time.Now().Unix())
			payload := event + strings.Repeat(" ", tc.size-len(event))
			response, ran, unread := serveSignedWebhook(secret, signingKey, payload)

			assert.Equal(t, tc.status, response.Code)
			assert.Equal(t, tc.status == http.StatusOK, ran)
			if tc.size > 1<<20+1 {
				assert.Positive(t, unread)
			}
		})
	}
}

func serveSignedWebhook(secret string, signingKey []byte, payload string) (*httptest.ResponseRecorder, bool, int) {
	now := time.Now().Unix()
	mac := hmac.New(sha256.New, signingKey)
	mac.Write([]byte(fmt.Sprintf("%d.%s", now, payload)))

	ran := false
	router := gin.New()
	router.POST("/webhook", ClerkWebhookHandler(secret), func(c *gin.Context) {
		ran = true
		c.String(http.StatusOK, "handled")
	})

	body := strings.NewReader(payload)
	request := httptest.NewRequest(http.MethodPost, "/webhook", body)
	request.Header.Set("svix-id", "msg_test")
	request.Header.Set("svix-timestamp", strconv.FormatInt(now, 10))
	request.Header.Set("svix-signature", "v1,"+base64.StdEncoding.EncodeToString(mac.Sum(nil)))
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	return response, ran, body.Len()
}
