//go:build unit

package onetimeaccess

// Plora change, see CHANGES.md ("Sign-up by email code")

import (
	"context"
	"errors"
	"regexp"
	"testing"
	"time"

	"github.com/italypaleale/francis/host/local"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/pocket-id/pocket-id/backend/internal/appconfig"
	"github.com/pocket-id/pocket-id/backend/internal/apperror"
	"github.com/pocket-id/pocket-id/backend/internal/auditlogs"
	"github.com/pocket-id/pocket-id/backend/internal/dto"
	"github.com/pocket-id/pocket-id/backend/internal/model"
	testutils "github.com/pocket-id/pocket-id/backend/internal/utils/testing"
)

type sentCode struct{ email, code string }

type capturingEmailSender struct{ sent chan sentCode }

func (c capturingEmailSender) SendOneTimeAccessEmail(_ context.Context, _ *appconfig.AppConfigModel, _, email, code, _, _, _ string) error {
	c.sent <- sentCode{email: email, code: code}
	return nil
}

type fakeUserCreator struct{}

func (fakeUserCreator) CreateUserInternal(ctx context.Context, _ *appconfig.AppConfigModel, input dto.UserCreateDto, _ bool, tx *gorm.DB) (model.User, error) {
	user := model.User{
		Username:      input.Username,
		Email:         input.Email,
		EmailVerified: input.EmailVerified,
		FirstName:     input.FirstName,
		LastName:      input.LastName,
		DisplayName:   input.DisplayName,
	}
	err := tx.WithContext(ctx).Create(&user).Error
	return user, err
}

func newSignUpServiceForTest(t *testing.T) (*Service, *fakeAuditLogger, chan sentCode, *gorm.DB) {
	t.Helper()
	db := testutils.NewDatabaseForTest(t)
	auditLog := &fakeAuditLogger{}
	sent := make(chan sentCode, 4)

	var svc *Service
	testutils.NewActorHostForTest(t, func(t *testing.T, h *local.Host) {
		require.NoError(t, h.RegisterActor(TokenActorType, NewTokenActor))
		svc = newService(Dependencies{
			DB:           db,
			Signer:       fakeSigner{},
			AuditLog:     auditLog,
			UserProvider: fakeUserProvider{db: db},
			EmailSender:  capturingEmailSender{sent: sent},
			UserCreator:  fakeUserCreator{},
		}, h.Service())
	})
	return svc, auditLog, sent, db
}

func signUpTestConfig() *appconfig.AppConfigModel {
	cfg := appconfig.NewTestConfig(nil)
	cfg.EmailOneTimeAccessAsUnauthenticatedEnabled = "true"
	return cfg
}

func waitForCode(t *testing.T, sent chan sentCode) sentCode {
	t.Helper()
	select {
	case s := <-sent:
		return s
	case <-time.After(5 * time.Second):
		t.Fatal("no code was emailed")
		return sentCode{}
	}
}

func TestSignUpByEmailCode(t *testing.T) {
	svc, auditLog, sent, db := newSignUpServiceForTest(t)
	cfg := signUpTestConfig()

	deviceToken, err := svc.RequestOneTimeAccessEmailAsUnauthenticatedUser(t.Context(), cfg, "new@example.com", "/authorize")
	require.NoError(t, err)
	mail := waitForCode(t, sent)
	require.Equal(t, "new@example.com", mail.email)
	require.Regexp(t, `^[0-9]{6}$`, mail.code)

	// No account exists until the sign-up is completed
	var count int64
	require.NoError(t, db.Model(&model.User{}).Count(&count).Error)
	require.Zero(t, count)

	// The code is answered with a sign-up ticket, not a session
	_, _, err = svc.ExchangeToken(t.Context(), cfg, mail.code, deviceToken, "", "", "")
	var signUp *SignUpRequiredError
	require.True(t, errors.As(err, &signUp))
	require.Equal(t, "new@example.com", signUp.Email)

	user, tokens, err := svc.CompleteSignUp(t.Context(), cfg, signUpCompleteDto{Ticket: signUp.Ticket, Name: "  Asha "}, "", "", "")
	require.NoError(t, err)
	require.NotEmpty(t, tokens.AccessToken)
	require.Equal(t, "Asha", user.DisplayName)
	require.Equal(t, "Asha", user.FullName())
	require.Empty(t, user.FirstName)
	require.Empty(t, user.LastName)
	require.Equal(t, "new@example.com", *user.Email)
	require.True(t, user.EmailVerified)
	require.Regexp(t, regexp.MustCompile(`^[a-z]{10}$`), user.Username)
	require.Contains(t, auditLog.events, auditlogs.EventAccountCreated)

	// The ticket works once
	_, _, err = svc.CompleteSignUp(t.Context(), cfg, signUpCompleteDto{Ticket: signUp.Ticket, Name: "Asha"}, "", "", "")
	require.True(t, apperror.IsCode(err, apperror.CodeTokenInvalidOrExpired))

	// The address now has an account, so the next code signs in
	deviceToken, err = svc.RequestOneTimeAccessEmailAsUnauthenticatedUser(t.Context(), cfg, "new@example.com", "")
	require.NoError(t, err)
	mail = waitForCode(t, sent)
	signedIn, _, err := svc.ExchangeToken(t.Context(), cfg, mail.code, deviceToken, "", "", "")
	require.NoError(t, err)
	require.Equal(t, user.ID, signedIn.ID)
}

func TestSignUpTicketKeptWhenNameMissing(t *testing.T) {
	svc, _, sent, _ := newSignUpServiceForTest(t)
	cfg := signUpTestConfig()

	deviceToken, err := svc.RequestOneTimeAccessEmailAsUnauthenticatedUser(t.Context(), cfg, "new@example.com", "")
	require.NoError(t, err)
	mail := waitForCode(t, sent)
	_, _, err = svc.ExchangeToken(t.Context(), cfg, mail.code, deviceToken, "", "", "")
	var signUp *SignUpRequiredError
	require.True(t, errors.As(err, &signUp))

	_, _, err = svc.CompleteSignUp(t.Context(), cfg, signUpCompleteDto{Ticket: signUp.Ticket, Name: "   "}, "", "", "")
	require.Error(t, err)

	// The ticket was given back, so the corrected form works
	_, _, err = svc.CompleteSignUp(t.Context(), cfg, signUpCompleteDto{Ticket: signUp.Ticket, Name: "Asha"}, "", "", "")
	require.NoError(t, err)
}

func TestSignUpTicketRejectsLoginCodes(t *testing.T) {
	svc, _, _, _ := newSignUpServiceForTest(t)
	_, _, err := svc.CompleteSignUp(t.Context(), signUpTestConfig(), signUpCompleteDto{Ticket: "123456", Name: "A"}, "", "", "")
	require.True(t, apperror.IsCode(err, apperror.CodeTokenInvalidOrExpired))
}

func TestSignUpNameRules(t *testing.T) {
	svc, _, sent, _ := newSignUpServiceForTest(t)
	cfg := signUpTestConfig()

	deviceToken, err := svc.RequestOneTimeAccessEmailAsUnauthenticatedUser(t.Context(), cfg, "new@example.com", "")
	require.NoError(t, err)
	mail := waitForCode(t, sent)
	_, _, err = svc.ExchangeToken(t.Context(), cfg, mail.code, deviceToken, "", "", "")
	var signUp *SignUpRequiredError
	require.True(t, errors.As(err, &signUp))

	for _, bad := range []string{"Ravi Kumar", "Ravikumarsimha", "R", "Ravi2", "Ravi_K", "Ravi.", "R@vi", "Ravi-K", "रवि", "Zoë"} {
		_, _, err = svc.CompleteSignUp(t.Context(), cfg, signUpCompleteDto{Ticket: signUp.Ticket, Name: bad}, "", "", "")
		require.Error(t, err, bad)
	}

	// One word, trimmed
	user, _, err := svc.CompleteSignUp(t.Context(), cfg, signUpCompleteDto{Ticket: signUp.Ticket, Name: "  Sunny  "}, "", "", "")
	require.NoError(t, err)
	require.Equal(t, "Sunny", user.DisplayName)
}
