package auth

import (
	"context"
	"encoding/json/v2"
	"errors"
	"net/http"

	"github.com/Robernetes/popgres/tools/types"
	"github.com/golang-jwt/jwt/v5"
	"github.com/spf13/cast"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/twitch"
)

func init() {
	Providers[NameTwitch] = wrapFactory(NewTwitchProvider)
}

var _ Provider = (*Twitch)(nil)

// NameTwitch is the unique name of the Twitch provider.
const NameTwitch string = "twitch"

// Twitch allows authentication via Twitch OAuth2.
type Twitch struct {
	BaseProvider
}

// NewTwitchProvider creates new Twitch provider instance with some defaults.
func NewTwitchProvider() *Twitch {
	return &Twitch{BaseProvider{
		ctx:         context.Background(),
		order:       23,
		logo:        `<svg xmlns="http://www.w3.org/2000/svg" width="256" height="268" preserveAspectRatio="xMidYMid"><path fill="#5a3e85" d="M17 0 0 47v186h64v35h35l35-35h52l70-70V0zm24 23h192v128l-41 41h-64l-35 35v-35H41zm64 117h23V70h-23zm64 0h23V70h-23z"/></svg>`,
		displayName: "Twitch",
		pkce:        true,
		scopes:      []string{"openid", "user:read:email"},
		authURL:     twitch.Endpoint.AuthURL,
		tokenURL:    twitch.Endpoint.TokenURL,
		userInfoURL: "https://api.twitch.tv/helix/users",
	}}
}

// BuildAuthURL implements Provider.BuildAuthURL() interface method.
//
// popgres: it requests the email claims of the id_token because the
// user api doesn't return whether the email is verified.
func (p *Twitch) BuildAuthURL(state string, opts ...oauth2.AuthCodeOption) string {
	claims := oauth2.SetAuthURLParam("claims", `{"id_token":{"email":null,"email_verified":null}}`)

	return p.BaseProvider.BuildAuthURL(state, append([]oauth2.AuthCodeOption{claims}, opts...)...)
}

// FetchAuthUser returns an AuthUser instance based the Twitch's user api.
//
// The email is from the id_token (see [Twitch.BuildAuthURL]) and it is
// empty if there is no such token or if the email is not verified.
//
// API reference: https://dev.twitch.tv/docs/api/reference#get-users
func (p *Twitch) FetchAuthUser(token *oauth2.Token) (*AuthUser, error) {
	data, err := p.FetchRawUserInfo(token)
	if err != nil {
		return nil, err
	}

	rawUser := map[string]any{}
	if err := json.Unmarshal(data, &rawUser); err != nil {
		return nil, err
	}

	extracted := struct {
		Data []struct {
			Id              string `json:"id"`
			Login           string `json:"login"`
			DisplayName     string `json:"display_name"`
			ProfileImageURL string `json:"profile_image_url"`
		} `json:"data"`
	}{}
	if err := json.Unmarshal(data, &extracted); err != nil {
		return nil, err
	}

	if len(extracted.Data) == 0 {
		return nil, errors.New("failed to fetch AuthUser data")
	}

	user := &AuthUser{
		Id:           extracted.Data[0].Id,
		Name:         extracted.Data[0].DisplayName,
		Username:     extracted.Data[0].Login,
		Email:        p.extractIdTokenVerifiedEmail(token, extracted.Data[0].Id),
		AvatarURL:    extracted.Data[0].ProfileImageURL,
		RawUser:      rawUser,
		AccessToken:  token.AccessToken,
		RefreshToken: token.RefreshToken,
	}

	user.Expiry, _ = types.ParseDateTime(token.Expiry)

	return user, nil
}

// extractIdTokenVerifiedEmail returns the verified email from
// the id_token of the specified user (if there is any).
func (p *Twitch) extractIdTokenVerifiedEmail(trustedIdToken *oauth2.Token, userId string) string {
	idToken, _ := trustedIdToken.Extra("id_token").(string)
	if idToken == "" {
		return ""
	}

	claims := jwt.MapClaims{}
	_, _, err := jwt.NewParser().ParseUnverified(idToken, claims)
	if err != nil {
		return ""
	}

	// loosely validate common claims
	// (we don't check the signature because the token is expected to be
	// from a trusted source, usually from a direct TLS communication with the provider)
	jwtValidator := jwt.NewValidator(
		jwt.WithIssuedAt(),
		jwt.WithLeeway(idTokenLeeway),
		jwt.WithSubject(userId),
	)
	if err := jwtValidator.Validate(claims); err != nil {
		return ""
	}

	if !cast.ToBool(claims["email_verified"]) {
		return ""
	}

	email, _ := claims["email"].(string)

	return email
}

// FetchRawUserInfo implements Provider.FetchRawUserInfo interface method.
//
// This differ from BaseProvider because Twitch requires the Client-Id header.
func (p *Twitch) FetchRawUserInfo(token *oauth2.Token) ([]byte, error) {
	req, err := http.NewRequestWithContext(p.ctx, "GET", p.userInfoURL, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Client-Id", p.clientId)

	return p.sendRawUserInfoRequest(req, token)
}
