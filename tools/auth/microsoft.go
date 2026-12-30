package auth

import (
	"context"
	"encoding/json/v2"
	"errors"
	"net/url"
	"slices"
	"strings"

	"github.com/Robernetes/popgres/tools/types"
	"github.com/golang-jwt/jwt/v5"
	"github.com/spf13/cast"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/microsoft"
)

func init() {
	Providers[NameMicrosoft] = wrapFactory(NewMicrosoftProvider)
}

var _ Provider = (*Microsoft)(nil)

// NameMicrosoft is the unique name of the Microsoft provider.
const NameMicrosoft string = "microsoft"

// extraIdTokenEmailClaim is the name of the extra map entry that
// specifies which email extraction method to use
const extraIdTokenEmailClaim string = "idTokenEmailClaim"

// Microsoft allows authentication via Azure AD/Entra ID OAuth2.
type Microsoft struct {
	BaseProvider
}

// NewMicrosoftProvider creates new Microsoft AD provider instance with some defaults.
func NewMicrosoftProvider() *Microsoft {
	endpoints := microsoft.AzureADEndpoint("")
	return &Microsoft{BaseProvider{
		ctx:         context.Background(),
		order:       3,
		logo:        `<svg xmlns="http://www.w3.org/2000/svg" width="256" height="256" preserveAspectRatio="xMidYMid"><path fill="#f1511b" d="M122 122H0V0h122z"/><path fill="#80cc28" d="M256 122H134V0h122z"/><path fill="#00adef" d="M122 256H0V134h122z"/><path fill="#fbbc09" d="M256 256H134V134h122z"/></svg>`,
		displayName: "Microsoft",
		pkce:        true,
		scopes:      []string{"User.Read"},
		authURL:     endpoints.AuthURL,
		tokenURL:    endpoints.TokenURL,
		userInfoURL: "https://graph.microsoft.com/v1.0/me",
	}}
}

// SetExtra implements Provider.SetExtra() interface method.
//
// If the [extraIdTokenEmailClaim] data is set it will also add "openid"
// to the list of default scopes in order to be able to get an id_token.
func (p *Microsoft) SetExtra(data map[string]any) {
	p.extra = data

	if cast.ToString(p.extra[extraIdTokenEmailClaim]) != "" {
		scopes := p.Scopes()
		if !slices.Contains(scopes, "openid") {
			scopes = append(scopes, "openid")
			p.SetScopes(scopes)
		}
	}
}

// BuildAuthURL implements Provider.BuildAuthURL() interface method.
//
// popgres: it requests also an id_token with the user email
// if the multi-tenant default is used (see [Microsoft.isMultiTenant]).
func (p *Microsoft) BuildAuthURL(state string, opts ...oauth2.AuthCodeOption) string {
	if cast.ToString(p.extra[extraIdTokenEmailClaim]) == "" && p.isMultiTenant() {
		scopes := slices.Clone(p.Scopes())
		for _, scope := range []string{"openid", "email"} {
			if !slices.Contains(scopes, scope) {
				scopes = append(scopes, scope)
			}
		}

		opts = append([]oauth2.AuthCodeOption{oauth2.SetAuthURLParam("scope", strings.Join(scopes, " "))}, opts...)
	}

	return p.BaseProvider.BuildAuthURL(state, opts...)
}

// isMultiTenant reports whether the provider accepts the users of any
// Microsoft Entra ID tenant.
//
// It checks the token URL because the auth URL can be changed by the user
// that signs in, but the code is always exchanged with the token URL.
func (p *Microsoft) isMultiTenant() bool {
	parsed, err := url.Parse(p.tokenURL)
	if err != nil {
		return true
	}

	tenant, _, _ := strings.Cut(strings.TrimLeft(parsed.Path, "/"), "/")

	return strings.EqualFold(tenant, "common") || strings.EqualFold(tenant, "organizations")
}

// FetchAuthUser returns an AuthUser instance based on the Microsoft's user api.
//
// Graph explorer:  https://developer.microsoft.com/en-us/graph/graph-explorer
// API reference:   https://learn.microsoft.com/en-us/graph/api/user-get
// Optional claims: https://learn.microsoft.com/en-us/entra/identity-platform/optional-claims-reference
func (p *Microsoft) FetchAuthUser(token *oauth2.Token) (*AuthUser, error) {
	// @todo with the future update to v2 endpoint consider skipping the request
	// if id_token is available (we need to make sure that the graph's id is the same as id_token's sub!)
	data, err := p.FetchRawUserInfo(token)
	if err != nil {
		return nil, err
	}

	rawUser := map[string]any{}
	if err := json.Unmarshal(data, &rawUser); err != nil {
		return nil, err
	}

	extracted := struct {
		Id   string `json:"id"`
		Name string `json:"displayName"`
		Mail string `json:"mail"`
	}{}
	if err := json.Unmarshal(data, &extracted); err != nil {
		return nil, err
	}

	user := &AuthUser{
		Id:           extracted.Id,
		Name:         extracted.Name,
		RawUser:      rawUser,
		AccessToken:  token.AccessToken,
		RefreshToken: token.RefreshToken,
	}

	user.Expiry, _ = types.ParseDateTime(token.Expiry)

	// decide which email to trust and assign
	switch p.extra[extraIdTokenEmailClaim] {
	case "any_verified":
		user.Email = p.extractIdTokenAnyVerifiedEmail(token)
	case "verified_primary_email":
		user.Email = p.extractIdTokenVerifiedPrimaryEmail(token)
	case "email_and_xms_edov":
		user.Email = p.extractIdTokenVerifiedXmsEdovEmail(token)
	case "email":
		user.Email = p.extractIdTokenEmail(token)
	default:
		// popgres: the admins of any tenant can set the "mail" of their users
		// to an address that they don't own, so it can't be trusted if the app
		// accepts users from all tenants
		// (https://learn.microsoft.com/en-us/entra/identity-platform/migrate-off-email-claim-authorization)
		if p.isMultiTenant() {
			user.Email = p.extractIdTokenAnyVerifiedEmail(token)
			break
		}

		// This is kept to avoid introducing breaking changes and generally
		// it is considered safe because the provider was originally created
		// for single-tenants apps. Furthermore the value is expected to be
		// synced with the id_token's `email` claim which since 2023
		// by *default* would be empty if it is unverified.
		user.Email = extracted.Mail
	}

	return user, nil
}

func (p *Microsoft) extractIdTokenClaims(trustedIdToken *oauth2.Token) (jwt.MapClaims, error) {
	idToken, _ := trustedIdToken.Extra("id_token").(string)
	if idToken == "" {
		return nil, errors.New("empty id_token")
	}

	claims := jwt.MapClaims{}
	_, _, err := jwt.NewParser().ParseUnverified(idToken, claims)
	if err != nil {
		return nil, err
	}

	// loosely validate common claims
	// (we don't check the signature because the token is expected to be
	// from a trusted source, usually from a direct TLS communication with the provider)
	jwtValidator := jwt.NewValidator(
		jwt.WithIssuedAt(),
		jwt.WithLeeway(idTokenLeeway),
	)
	err = jwtValidator.Validate(claims)
	if err != nil {
		return nil, err
	}

	return claims, nil
}

func (p *Microsoft) extractIdTokenAnyVerifiedEmail(trustedIdToken *oauth2.Token) string {
	email := p.extractIdTokenVerifiedPrimaryEmail(trustedIdToken)
	if email == "" {
		email = p.extractIdTokenVerifiedXmsEdovEmail(trustedIdToken)
	}

	return email
}

func (p *Microsoft) extractIdTokenVerifiedPrimaryEmail(trustedIdToken *oauth2.Token) string {
	claims, _ := p.extractIdTokenClaims(trustedIdToken)

	// popgres: the claim could be a list
	switch v := claims["verified_primary_email"].(type) {
	case string:
		return v
	case []any:
		if len(v) > 0 {
			email, _ := v[0].(string)
			return email
		}
	}

	return ""
}

func (p *Microsoft) extractIdTokenVerifiedXmsEdovEmail(trustedIdToken *oauth2.Token) string {
	claims, _ := p.extractIdTokenClaims(trustedIdToken)

	if !cast.ToBool(claims["xms_edov"]) {
		return ""
	}

	email, _ := claims["email"].(string)

	return email
}

func (p *Microsoft) extractIdTokenEmail(trustedIdToken *oauth2.Token) string {
	claims, _ := p.extractIdTokenClaims(trustedIdToken)

	email, _ := claims["email"].(string)

	return email
}
