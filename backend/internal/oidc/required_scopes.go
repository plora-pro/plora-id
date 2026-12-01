package oidc

import (
	"slices"
	"strings"

	"github.com/pocket-id/pocket-id/backend/internal/apperror"
	"github.com/pocket-id/pocket-id/backend/internal/common"
)

// Plora change, see CHANGES.md ("Required consent scopes per client")
// Configured required scopes apply only to the named client, leaving unrelated apps unchanged
func configuredRequiredScopes(clientID, policy string) []string {
	result := []string{}
	for entry := range strings.SplitSeq(policy, ";") {
		id, values, ok := strings.Cut(strings.TrimSpace(entry), ":")
		if !ok || strings.TrimSpace(id) != clientID {
			continue
		}
		for _, scope := range strings.Fields(strings.ReplaceAll(values, ",", " ")) {
			if !slices.Contains(result, scope) {
				result = append(result, scope)
			}
		}
	}
	return result
}

func requiredScopesForClient(clientID string) []string {
	result := []string{"openid"}
	for _, scope := range configuredRequiredScopes(clientID, common.EnvConfig.OidcRequiredScopes) {
		if !slices.Contains(result, scope) {
			result = append(result, scope)
		}
	}
	return result
}

func validateRequiredScopeRequest(clientID string, requested []string) error {
	for _, scope := range configuredRequiredScopes(clientID, common.EnvConfig.OidcRequiredScopes) {
		if !slices.Contains(requested, scope) {
			return apperror.ValidationMessage("scope required for this client: " + scope)
		}
	}
	return nil
}

// Reject a partial approval instead of silently granting information the user did not approve
func validateRequiredScopeConsent(clientID string, requested, approved []string) error {
	if err := validateRequiredScopeRequest(clientID, requested); err != nil {
		return err
	}
	if approved == nil {
		return nil
	}
	for _, scope := range configuredRequiredScopes(clientID, common.EnvConfig.OidcRequiredScopes) {
		if !slices.Contains(approved, scope) {
			return apperror.ValidationMessage("consent required for scope: " + scope)
		}
	}
	return nil
}
