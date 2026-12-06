package oidc

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/pocket-id/fosite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/pocket-id/pocket-id/backend/internal/appconfig"
	"github.com/pocket-id/pocket-id/backend/internal/model"
	datatype "github.com/pocket-id/pocket-id/backend/internal/model/types"
	testutils "github.com/pocket-id/pocket-id/backend/internal/utils/testing"
)

// Plora change, see CHANGES.md ("Groups in access tokens")
// These tests drive a real authorization code and refresh flow through the token endpoint and check the groups claim of the issued access tokens
func TestAccessTokenGroups(t *testing.T) {
	gin.SetMode(gin.TestMode)

	const (
		baseURL     = "https://issuer.example.com"
		secret      = "test-secret"
		clientID    = "groups-client"
		userID      = "groups-user"
		redirectURI = "https://app.example.com/callback"
		verifier    = "groups-test-code-verifier-with-enough-entropy-0123456789"
	)

	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)

	type fixture struct {
		db       *gorm.DB
		provider *oidcProvider
		handler  *tokenHandler
		claims   *ClaimsService
		user     model.User
	}

	setup := func(t *testing.T) fixture {
		t.Helper()
		db := testutils.NewDatabaseForTest(t)
		require.NoError(t, db.Create(&model.OidcClient{
			Base:         model.Base{ID: clientID},
			Name:         "Groups client",
			IsPublic:     true,
			PkceEnabled:  true,
			CallbackURLs: datatype.StringList{redirectURI},
		}).Error)

		user := model.User{Base: model.Base{ID: userID}, Username: "groupsuser"}
		require.NoError(t, db.Create(&user).Error)

		provider, err := newProvider(NewStore(db, nil), nil, testTokenSigner{key: key}, Config{
			BaseURL:      baseURL,
			TokenBaseURL: baseURL,
			Secret:       []byte(secret),
		}, nil)
		require.NoError(t, err)

		claims := newClaimsService(db, nil, baseURL, nil, appconfig.StaticResolver{})
		return fixture{db: db, provider: provider, handler: newTokenHandler(provider, claims, nil), claims: claims, user: user}
	}

	addGroup := func(t *testing.T, f fixture, name string) {
		t.Helper()
		group := model.UserGroup{Base: model.Base{ID: "group-" + name}, Name: name, FriendlyName: name}
		require.NoError(t, f.db.Create(&group).Error)
		require.NoError(t, f.db.Model(&f.user).Association("UserGroups").Append(&group))
	}

	// authorizeCode runs the authorize step the way the authorization service does and returns the issued code
	authorizeCode := func(t *testing.T, f fixture, scope string) string {
		t.Helper()
		digest := sha256.Sum256([]byte(verifier))
		query := url.Values{
			"client_id":             {clientID},
			"response_type":         {"code"},
			"scope":                 {scope},
			"state":                 {"state-with-enough-entropy"},
			"nonce":                 {"nonce-with-enough-entropy"},
			"redirect_uri":          {redirectURI},
			"code_challenge":        {base64.RawURLEncoding.EncodeToString(digest[:])},
			"code_challenge_method": {"S256"},
		}
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/oidc/authorize?"+query.Encode(), nil)
		ar, err := f.provider.NewAuthorizeRequest(req.Context(), req)
		require.NoError(t, err)
		for _, s := range ar.GetRequestedScopes() {
			ar.GrantScope(s)
		}
		ar.GrantAudience(clientID)

		session := NewAuthenticatedSession(userID, "otp", time.Now().UTC(), ar.GetRequestedAt())
		require.NoError(t, f.claims.applyIDTokenClaims(t.Context(), session, ar.GetGrantedScopes()))

		response, err := f.provider.NewAuthorizeResponse(t.Context(), ar, session)
		require.NoError(t, err)
		code := response.GetParameters().Get("code")
		require.NotEmpty(t, code)
		return code
	}

	callToken := func(t *testing.T, f fixture, form url.Values) map[string]any {
		t.Helper()
		form.Set("client_id", clientID)
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/oidc/token", strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Request = req
		f.handler.token(c)

		var body map[string]any
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
		require.NotEmpty(t, body["access_token"], "expected an access token, got error: %v (%v)", body["error"], body["error_description"])
		return body
	}

	exchangeCode := func(t *testing.T, f fixture, code string) map[string]any {
		t.Helper()
		return callToken(t, f, url.Values{
			"grant_type":    {"authorization_code"},
			"code":          {code},
			"redirect_uri":  {redirectURI},
			"code_verifier": {verifier},
		})
	}

	refresh := func(t *testing.T, f fixture, refreshToken string) map[string]any {
		t.Helper()
		return callToken(t, f, url.Values{
			"grant_type":    {"refresh_token"},
			"refresh_token": {refreshToken},
		})
	}

	introspectedGroups := func(t *testing.T, f fixture, accessToken string) (any, bool) {
		t.Helper()
		_, requester, err := f.provider.IntrospectToken(t.Context(), accessToken, fosite.AccessToken, NewEmptySession())
		require.NoError(t, err)
		groups, ok := requester.GetSession().(*Session).GetExtraClaims()["groups"]
		return groups, ok
	}

	t.Run("code grant and refresh carry the user's current groups", func(t *testing.T) {
		f := setup(t)
		addGroup(t, f, "affiliate-user")

		// The code grant's access token carries the same groups as the ID token
		body := exchangeCode(t, f, authorizeCode(t, f, "openid groups offline_access"))
		accessClaims := decodeJWTPart(t, body["access_token"].(string), 1)
		require.Equal(t, []any{"affiliate-user"}, accessClaims["groups"])
		idClaims := decodeJWTPart(t, body["id_token"].(string), 1)
		require.Equal(t, []any{"affiliate-user"}, idClaims["groups"])
		groups, ok := introspectedGroups(t, f, body["access_token"].(string))
		require.True(t, ok)
		require.ElementsMatch(t, []any{"affiliate-user"}, groups)

		// A group added after sign-in shows up in the access token issued on refresh
		addGroup(t, f, "affiliate-admin")
		require.NotEmpty(t, body["refresh_token"])
		refreshed := refresh(t, f, body["refresh_token"].(string))
		accessClaims = decodeJWTPart(t, refreshed["access_token"].(string), 1)
		require.ElementsMatch(t, []any{"affiliate-user", "affiliate-admin"}, accessClaims["groups"])
		groups, ok = introspectedGroups(t, f, refreshed["access_token"].(string))
		require.True(t, ok)
		require.ElementsMatch(t, []any{"affiliate-user", "affiliate-admin"}, groups)

		// A group removed after the last refresh is gone from the next refreshed access token
		require.NoError(t, f.db.Model(&f.user).Association("UserGroups").Delete(&model.UserGroup{Base: model.Base{ID: "group-affiliate-user"}}))
		refreshed = refresh(t, f, refreshed["refresh_token"].(string))
		accessClaims = decodeJWTPart(t, refreshed["access_token"].(string), 1)
		require.Equal(t, []any{"affiliate-admin"}, accessClaims["groups"])
	})

	t.Run("a token generated without the groups scope never carries a stale claim", func(t *testing.T) {
		f := setup(t)

		session := NewAuthenticatedSession(userID, "otp", time.Now().UTC(), time.Now().UTC())
		session.SetExpiresAt(fosite.AccessToken, time.Now().UTC().Add(time.Hour))
		applyGroupsToAccessToken(session, map[string]any{"groups": []string{"stale"}})
		request := fosite.NewAccessRequest(session)
		request.Client = Client{OidcClient: model.OidcClient{Base: model.Base{ID: clientID}}}
		request.GrantedScope = fosite.Arguments{"openid"}
		request.GrantedAudience = fosite.Arguments{clientID}

		token, _, err := f.provider.accessToken.GenerateAccessToken(t.Context(), request)
		require.NoError(t, err)
		require.NotContains(t, decodeJWTPart(t, token, 1), "groups")
		_, ok := session.accessTokenGroups()
		require.False(t, ok)
	})

	t.Run("a user without groups gets an empty groups claim", func(t *testing.T) {
		f := setup(t)

		body := exchangeCode(t, f, authorizeCode(t, f, "openid groups"))
		accessClaims := decodeJWTPart(t, body["access_token"].(string), 1)
		require.Contains(t, accessClaims, "groups")
		require.Empty(t, accessClaims["groups"])
	})

	t.Run("no groups claim without the groups scope", func(t *testing.T) {
		f := setup(t)
		addGroup(t, f, "affiliate-user")

		body := exchangeCode(t, f, authorizeCode(t, f, "openid offline_access"))
		accessClaims := decodeJWTPart(t, body["access_token"].(string), 1)
		require.NotContains(t, accessClaims, "groups")
		_, ok := introspectedGroups(t, f, body["access_token"].(string))
		require.False(t, ok)

		refreshed := refresh(t, f, body["refresh_token"].(string))
		accessClaims = decodeJWTPart(t, refreshed["access_token"].(string), 1)
		require.NotContains(t, accessClaims, "groups")
	})
}
