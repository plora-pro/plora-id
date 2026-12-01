package oidc

import (
	"testing"

	"github.com/pocket-id/pocket-id/backend/internal/common"
	"github.com/stretchr/testify/require"
)

// Plora change, see CHANGES.md ("Required consent scopes per client")
func TestRequiredScopesPerClient(t *testing.T) {
	previous := common.EnvConfig.OidcRequiredScopes
	common.EnvConfig.OidcRequiredScopes = "admin:openid groups profile email;other:openid email"
	t.Cleanup(func() { common.EnvConfig.OidcRequiredScopes = previous })
	require.Equal(t, []string{"openid", "groups", "profile", "email"}, requiredScopesForClient("admin"))
	require.Equal(t, []string{"openid"}, requiredScopesForClient("unrelated"))
	requested := []string{"openid", "groups", "profile", "email"}
	require.NoError(t, validateRequiredScopeConsent("admin", requested, requested))
	require.NoError(t, validateRequiredScopeConsent("admin", requested, nil))
	require.Error(t, validateRequiredScopeConsent("admin", requested, []string{}))
	session := &InteractionSession{ClientID: "admin", Scopes: requested}
	require.Error(t, narrowInteractionScopes(session, []string{}))
	require.Equal(t, requested, []string(session.Scopes))
	for _, omit := range requested {
		selected := []string{}
		for _, scope := range requested {
			if scope != omit {
				selected = append(selected, scope)
			}
		}
		require.Error(t, validateRequiredScopeConsent("admin", requested, selected))
		require.Error(t, validateRequiredScopeRequest("admin", selected))
	}
	require.NoError(t, validateRequiredScopeConsent("unrelated", requested, []string{}))
	require.Equal(t, []string{"openid", "email"}, configuredRequiredScopes("other", common.EnvConfig.OidcRequiredScopes))
}
