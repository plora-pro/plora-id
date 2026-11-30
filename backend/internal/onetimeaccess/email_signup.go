package onetimeaccess

// Plora change (see CHANGES.md, "Sign-up by email code"):
// an email address without an account gets a code too. Entering it proves the person owns the address; they then
// give their name, and only then is the account created and signed in. The username is
// generated: signUpUsernameLength random lowercase letters.
//
//  1. RequestOneTimeAccessEmailAsUnauthenticatedUser, for an unknown address: requestSignUpEmail stores a 6-digit
//     code like a login code, but with SignUpEmail instead of UserID, and emails it.
//  2. ExchangeToken, for such a code: consumes it and returns a *SignUpRequiredError holding a sign-up ticket
//     (valid signUpTicketTTL), which the handler answers with instead of a session.
//  3. CompleteSignUp: consumes the ticket, creates the user (email verified) and starts a session.

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/italypaleale/francis/actor"
	"gorm.io/gorm"

	"github.com/pocket-id/pocket-id/backend/internal/appconfig"
	"github.com/pocket-id/pocket-id/backend/internal/apperror"
	"github.com/pocket-id/pocket-id/backend/internal/auditlogs"
	"github.com/pocket-id/pocket-id/backend/internal/common"
	"github.com/pocket-id/pocket-id/backend/internal/dto"
	"github.com/pocket-id/pocket-id/backend/internal/model"
	"github.com/pocket-id/pocket-id/backend/internal/utils"
)

const (
	signUpCodeTTL      = 15 * time.Minute
	signUpTicketTTL    = 30 * time.Minute
	signUpTicketLength = 32
	// Tickets share the token actor type; the prefix keeps them apart from codes, which are digits or 12 characters
	signUpTicketPrefix = "signup-"
	// 26^10 possible usernames: a clash is practically impossible, and retried anyway
	signUpUsernameLength   = 10
	signUpUsernameAlphabet = "abcdefghijklmnopqrstuvwxyz"
	signUpNameMinLength    = 2
	signUpNameMaxLength    = 12
)

// A name is one word of English letters: the short name shown in greetings, banners and emails
var signUpNameRegex = regexp.MustCompile(`^[A-Za-z]+$`)

// UserCreator creates users, the same way upstream's own sign-up does
type UserCreator interface {
	CreateUserInternal(ctx context.Context, dbConfig *appconfig.AppConfigModel, input dto.UserCreateDto, isLdapSync bool, tx *gorm.DB) (model.User, error)
}

// SignUpRequiredError is returned by ExchangeToken for a sign-up code: the address is verified, and the account
// can be created with CompleteSignUp and the ticket
type SignUpRequiredError struct {
	Ticket string
	Email  string
}

func (e *SignUpRequiredError) Error() string { return "sign-up required" }

type signUpCompleteDto struct {
	Ticket string `json:"ticket" binding:"required"`
	// One name field, stored as the display name: tokens carry it as "name" (first and last name stay empty)
	Name string `json:"name" binding:"required,max=100" unorm:"nfc"` // the 2-12 letters rule is checked after extra spaces are removed
}

type signUpRequiredDto struct {
	SignUpRequired bool   `json:"signUpRequired"`
	Ticket         string `json:"ticket"`
	Email          string `json:"email"`
}

// requestSignUpEmail emails a sign-up code to an address that has no account, and returns the device token the code is bound to
func (s *Service) requestSignUpEmail(ctx context.Context, email, redirectPath string, dbConfig *appconfig.AppConfigModel) (string, error) {
	code, err := utils.GenerateRandomString(shortTokenLength, "0123456789")
	if err != nil {
		return "", err
	}
	deviceToken, err := utils.GenerateRandomAlphanumericString(deviceTokenLength)
	if err != nil {
		return "", err
	}

	state := TokenState{
		SignUpEmail: email,
		DeviceToken: &deviceToken,
		ExpiresAt:   time.Now().Round(time.Second).Add(signUpCodeTTL),
	}
	err = s.actorService.SetState(ctx, TokenActorType, tokenActorID(code, &deviceToken), state, &actor.SetStateOpts{TTL: signUpCodeTTL})
	if err != nil {
		return "", fmt.Errorf("error saving sign-up code state: %w", err)
	}

	// The same email as a login code, so the mail doesn't tell a reader of someone else's inbox anything either
	go func() {
		innerCtx := context.WithoutCancel(ctx)

		link := common.EnvConfig.AppURL + "/lc"
		linkWithCode := link + "/" + code
		if strings.HasPrefix(redirectPath, "/") {
			linkWithCode = linkWithCode + "?redirect=" + url.QueryEscape(redirectPath)
		}

		innerErr := s.emailSender.SendOneTimeAccessEmail(innerCtx, dbConfig, "", email, code, link, linkWithCode, utils.DurationToString(signUpCodeTTL))
		if innerErr != nil {
			slog.ErrorContext(innerCtx, "Failed to send sign-up code email", slog.Any("error", innerErr), slog.String("address", email))
		}
	}()

	return deviceToken, nil
}

// signUpTicketFor turns a consumed sign-up code into a sign-up ticket
func (s *Service) signUpTicketFor(ctx context.Context, email string) error {
	random, err := utils.GenerateRandomAlphanumericString(signUpTicketLength)
	if err != nil {
		return err
	}
	ticket := signUpTicketPrefix + random

	state := TokenState{SignUpEmail: email, ExpiresAt: time.Now().Round(time.Second).Add(signUpTicketTTL)}
	err = s.actorService.SetState(ctx, TokenActorType, ticket, state, &actor.SetStateOpts{TTL: signUpTicketTTL})
	if err != nil {
		return fmt.Errorf("error saving sign-up ticket state: %w", err)
	}

	return &SignUpRequiredError{Ticket: ticket, Email: email}
}

// CompleteSignUp creates the account for a sign-up ticket and signs the new user in
func (s *Service) CompleteSignUp(ctx context.Context, dbConfig *appconfig.AppConfigModel, input signUpCompleteDto, ipAddress, userAgent, browserToken string) (model.User, model.LoginTokens, error) {
	if !strings.HasPrefix(input.Ticket, signUpTicketPrefix) {
		return model.User{}, model.LoginTokens{}, apperror.TokenInvalidOrExpired()
	}

	res, err := s.actorService.Invoke(ctx, TokenActorType, input.Ticket, tokenMethodConsume, tokenConsumeRequest{})
	if err != nil {
		return model.User{}, model.LoginTokens{}, fmt.Errorf("error invoking sign-up ticket actor: %w", err)
	}
	var consumeRes tokenConsumeResponse
	if err = res.Decode(&consumeRes); err != nil {
		return model.User{}, model.LoginTokens{}, fmt.Errorf("error decoding sign-up ticket actor response: %w", err)
	}
	if consumeRes.Status != tokenConsumeOK || consumeRes.State.SignUpEmail == "" {
		return model.User{}, model.LoginTokens{}, apperror.TokenInvalidOrExpired()
	}

	// From here on, a failure gives the ticket back, so the user can correct the form and try again
	user, err := s.createSignUpUser(ctx, dbConfig, consumeRes.State.SignUpEmail, input, ipAddress, userAgent)
	if err != nil {
		s.restoreToken(ctx, input.Ticket, consumeRes.State)
		return model.User{}, model.LoginTokens{}, err
	}

	return s.completeTokenExchange(ctx, dbConfig, TokenState{UserID: user.ID}, ipAddress, userAgent, browserToken)
}

func (s *Service) createSignUpUser(ctx context.Context, dbConfig *appconfig.AppConfigModel, email string, input signUpCompleteDto, ipAddress, userAgent string) (model.User, error) {
	// Someone may have created an account for the address since the code was sent
	var count int64
	if err := s.db.WithContext(ctx).Model(&model.User{}).Where("email = ?", email).Count(&count).Error; err != nil {
		return model.User{}, err
	}
	if count > 0 {
		return model.User{}, apperror.AlreadyInUse("email")
	}

	// Trimmed; spaces inside are refused below
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return model.User{}, apperror.MissingField("name")
	}
	if n := utf8.RuneCountInString(name); n < signUpNameMinLength || n > signUpNameMaxLength {
		return model.User{}, apperror.InvalidField("name", "length", fmt.Sprintf("must be %d to %d characters", signUpNameMinLength, signUpNameMaxLength))
	}
	if !signUpNameRegex.MatchString(name) {
		return model.User{}, apperror.InvalidField("name", "invalid_format", "must be one word of English letters only")
	}

	username, err := s.newSignUpUsername(ctx)
	if err != nil {
		return model.User{}, err
	}

	tx := s.db.Begin()
	defer tx.Rollback()

	user, err := s.userCreator.CreateUserInternal(ctx, dbConfig, dto.UserCreateDto{
		Username:      username,
		Email:         &email,
		EmailVerified: true, // the code proved it
		DisplayName:   name,
	}, false, tx)
	if err != nil {
		return model.User{}, err
	}

	s.auditLog.Create(ctx, auditlogs.EventAccountCreated, ipAddress, userAgent, user.ID, auditlogs.Data{"method": "email_code_signup"}, tx)

	if err = tx.Commit().Error; err != nil {
		return model.User{}, err
	}

	return user, nil
}

// newSignUpUsername returns a random username of lowercase letters that no user has yet
func (s *Service) newSignUpUsername(ctx context.Context) (string, error) {
	for range 5 {
		username, err := utils.GenerateRandomString(signUpUsernameLength, signUpUsernameAlphabet)
		if err != nil {
			return "", err
		}
		var count int64
		if err = s.db.WithContext(ctx).Model(&model.User{}).Where("username = ?", username).Count(&count).Error; err != nil {
			return "", err
		}
		if count == 0 {
			return username, nil
		}
	}
	return "", errors.New("could not generate a free username")
}
