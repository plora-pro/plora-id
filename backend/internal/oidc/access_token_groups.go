package oidc

import "github.com/pocket-id/fosite"

// Plora change, see CHANGES.md ("Groups in access tokens")
// Access tokens carry the user's group names when the groups scope was granted, so app backends can authorize on the access token alone
// The claim is taken from the user's groups at the authorize step and again on every refresh, so a refreshed access token reflects group changes

const accessTokenGroupsClaim = "groups"

// applyGroupsToAccessToken copies the groups claim from the user's current claims into the access token claims of the session
// It never removes the claim: the code grant reaches the token endpoint before fosite copies the granted scopes, so the claim set at the authorize step must survive that call
// withoutUngrantedGroups drops the claim when the token is generated without the groups scope
func applyGroupsToAccessToken(session *Session, claims map[string]any) {
	groups, ok := claims[accessTokenGroupsClaim]
	if !ok {
		return
	}

	// GetJWTClaims makes sure the access token claims and their extra map exist
	session.GetJWTClaims()
	session.JWTClaims.Extra[accessTokenGroupsClaim] = groups
}

// withoutUngrantedGroups removes the groups claim from the access token claims when the token being generated was not granted the groups scope, for example after a refresh that narrowed the scopes
func withoutUngrantedGroups(requester fosite.Requester) {
	session, ok := requester.GetSession().(*Session)
	if !ok || session.JWTClaims == nil || requester.GetGrantedScopes().Has(accessTokenGroupsClaim) {
		return
	}
	delete(session.JWTClaims.Extra, accessTokenGroupsClaim)
}

// accessTokenGroups returns the groups claim stored in the access token claims of the session, if any
func (s *Session) accessTokenGroups() (any, bool) {
	if s == nil || s.JWTClaims == nil || s.JWTClaims.Extra == nil {
		return nil, false
	}

	groups, ok := s.JWTClaims.Extra[accessTokenGroupsClaim]
	return groups, ok
}
