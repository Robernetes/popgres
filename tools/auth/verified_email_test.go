package auth

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/oauth2"
)

// The AuthUser.Email is used to link the OAuth2 account with an existing
// auth record, so it must be always a verified address or empty.

// newTestServer responds with the body that is registered for the request path.
func newTestServer(t *testing.T, responses map[string]string) *httptest.Server {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
		body, ok := responses[req.URL.Path]
		if !ok {
			res.WriteHeader(http.StatusForbidden)
			return
		}
		_, _ = res.Write([]byte(body))
	}))
	t.Cleanup(server.Close)

	return server
}

func newTestTokenWithClaims(t *testing.T, claims jwt.MapClaims) *oauth2.Token {
	t.Helper()

	token := &oauth2.Token{AccessToken: "test"}
	if claims == nil {
		return token
	}

	idToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte("test"))
	if err != nil {
		t.Fatal(err)
	}

	return token.WithExtra(map[string]any{"id_token": idToken})
}

func TestNotionVerifiedEmail(t *testing.T) {
	scenarios := []struct {
		name     string
		person   string
		expected string
	}{
		{"verified", `{"email":"test@example.com","email_verified":true}`, "test@example.com"},
		{"unverified", `{"email":"test@example.com","email_verified":false}`, ""},
		{"missing state", `{"email":"test@example.com"}`, ""},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			server := newTestServer(t, map[string]string{
				"/me": `{"bot":{"owner":{"type":"user","user":{"id":"123","name":"test","person":` + s.person + `}}}}`,
			})

			p := NewNotionProvider()
			p.SetUserInfoURL(server.URL + "/me")

			user, err := p.FetchAuthUser(&oauth2.Token{AccessToken: "test"})
			if err != nil {
				t.Fatal(err)
			}

			if user.Id != "123" || user.Email != s.expected {
				t.Fatalf("Expected email %q, got %q (id %q)", s.expected, user.Email, user.Id)
			}
		})
	}
}

func TestGiteeVerifiedEmail(t *testing.T) {
	const list = `[
		{"email":"unconfirmed@example.com","state":"unconfirmed","scope":["primary"]},
		{"email":"public@example.com","state":"confirmed","scope":["committed"]},
		{"email":"primary@example.com","state":"confirmed","scope":["primary"]}
	]`

	scenarios := []struct {
		name     string
		profile  string
		emails   string // empty for a forbidden response
		expected string
	}{
		{"confirmed profile email", "public@example.com", list, "public@example.com"},
		{"confirmed profile email with different case", "Public@example.com", list, "public@example.com"},
		{"unconfirmed profile email", "unconfirmed@example.com", list, "primary@example.com"},
		{"unknown profile email", "other@example.com", list, "primary@example.com"},
		{"no profile email", "", list, "primary@example.com"},
		{"no confirmed emails", "test@example.com", `[{"email":"test@example.com","state":"unconfirmed","scope":["primary"]}]`, ""},
		{"private emails", "test@example.com", `{"email":"123+test@user.noreply.gitee.com"}`, ""},
		{"no access to the emails", "test@example.com", "", ""},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			responses := map[string]string{
				"/user": `{"id":123,"login":"test","email":"` + s.profile + `"}`,
			}
			if s.emails != "" {
				responses["/emails"] = s.emails
			}
			server := newTestServer(t, responses)

			p := NewGiteeProvider()
			p.SetUserInfoURL(server.URL + "/user")
			p.emailsURL = server.URL + "/emails"

			user, err := p.FetchAuthUser(&oauth2.Token{AccessToken: "test"})
			if err != nil {
				t.Fatal(err)
			}

			if user.Id != "123" || user.Email != s.expected {
				t.Fatalf("Expected email %q, got %q (id %q)", s.expected, user.Email, user.Id)
			}
		})
	}
}

func TestTwitchVerifiedEmail(t *testing.T) {
	now := time.Now()

	scenarios := []struct {
		name     string
		claims   jwt.MapClaims
		expected string
	}{
		{
			"verified",
			jwt.MapClaims{"sub": "123", "email": "test@example.com", "email_verified": true, "exp": now.Add(time.Hour).Unix()},
			"test@example.com",
		},
		{
			"unverified",
			jwt.MapClaims{"sub": "123", "email": "test@example.com", "email_verified": false, "exp": now.Add(time.Hour).Unix()},
			"",
		},
		{
			"missing state",
			jwt.MapClaims{"sub": "123", "email": "test@example.com", "exp": now.Add(time.Hour).Unix()},
			"",
		},
		{
			"different user",
			jwt.MapClaims{"sub": "456", "email": "test@example.com", "email_verified": true, "exp": now.Add(time.Hour).Unix()},
			"",
		},
		{
			"expired",
			jwt.MapClaims{"sub": "123", "email": "test@example.com", "email_verified": true, "exp": now.Add(-time.Hour).Unix()},
			"",
		},
		{"no id_token", nil, ""},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			server := newTestServer(t, map[string]string{
				"/users": `{"data":[{"id":"123","login":"test","display_name":"Test","email":"test@example.com"}]}`,
			})

			p := NewTwitchProvider()
			p.SetUserInfoURL(server.URL + "/users")

			user, err := p.FetchAuthUser(newTestTokenWithClaims(t, s.claims))
			if err != nil {
				t.Fatal(err)
			}

			if user.Id != "123" || user.Email != s.expected {
				t.Fatalf("Expected email %q, got %q (id %q)", s.expected, user.Email, user.Id)
			}
		})
	}
}

func TestTwitchBuildAuthURL(t *testing.T) {
	p := NewTwitchProvider()

	parsed, err := url.Parse(p.BuildAuthURL("test_state", oauth2.SetAuthURLParam("code_challenge", "test_challenge")))
	if err != nil {
		t.Fatal(err)
	}

	query := parsed.Query()

	if v := query.Get("claims"); v != `{"id_token":{"email":null,"email_verified":null}}` {
		t.Fatalf("Unexpected claims %q", v)
	}

	if v := query.Get("scope"); v != "openid user:read:email" {
		t.Fatalf("Unexpected scope %q", v)
	}

	if query.Get("state") != "test_state" || query.Get("code_challenge") != "test_challenge" {
		t.Fatalf("Missing state or custom option: %v", query)
	}
}

func TestMicrosoftVerifiedEmail(t *testing.T) {
	const (
		commonURL        = "https://login.microsoftonline.com/common/oauth2/v2.0/token"
		organizationsURL = "https://login.microsoftonline.com/Organizations/oauth2/v2.0/token"
		consumersURL     = "https://login.microsoftonline.com/consumers/oauth2/v2.0/token"
		tenantURL        = "https://login.microsoftonline.com/11111111-1111-1111-1111-111111111111/oauth2/v2.0/token"
	)

	primary := jwt.MapClaims{"verified_primary_email": []string{"primary@example.com"}}
	edov := jwt.MapClaims{"email": "edov@example.com", "xms_edov": true}
	notEdov := jwt.MapClaims{"email": "edov@example.com", "xms_edov": false}
	onlyEmail := jwt.MapClaims{"email": "claim@example.com"}

	scenarios := []struct {
		name     string
		tokenURL string // empty for the default one
		mode     string
		claims   jwt.MapClaims
		expected string
	}{
		{"default URL without id_token", "", "", nil, ""},
		{"common without id_token", commonURL, "", nil, ""},
		{"common with verified_primary_email", commonURL, "", primary, "primary@example.com"},
		{"common with xms_edov", commonURL, "", edov, "edov@example.com"},
		{"common with false xms_edov", commonURL, "", notEdov, ""},
		{"common with only the email claim", commonURL, "", onlyEmail, ""},
		{"organizations without id_token", organizationsURL, "", nil, ""},
		{"consumers", consumersURL, "", nil, "mail@example.com"},
		{"single tenant", tenantURL, "", nil, "mail@example.com"},
		{"common with explicit email mode", commonURL, "email", onlyEmail, "claim@example.com"},
		{"single tenant with explicit any_verified mode", tenantURL, "any_verified", onlyEmail, ""},
		{"single tenant with verified_primary_email mode", tenantURL, "verified_primary_email", primary, "primary@example.com"},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			server := newTestServer(t, map[string]string{
				"/me": `{"id":"123","displayName":"test","mail":"mail@example.com"}`,
			})

			p := NewMicrosoftProvider()
			p.SetUserInfoURL(server.URL + "/me")
			if s.tokenURL != "" {
				p.SetTokenURL(s.tokenURL)
			}
			if s.mode != "" {
				p.SetExtra(map[string]any{extraIdTokenEmailClaim: s.mode})
			}

			user, err := p.FetchAuthUser(newTestTokenWithClaims(t, s.claims))
			if err != nil {
				t.Fatal(err)
			}

			if user.Id != "123" || user.Email != s.expected {
				t.Fatalf("Expected email %q, got %q (id %q)", s.expected, user.Email, user.Id)
			}
		})
	}
}

func TestMicrosoftBuildAuthURL(t *testing.T) {
	scenarios := []struct {
		name     string
		tokenURL string
		mode     string
		expected []string
	}{
		{"multi-tenant", "https://login.microsoftonline.com/common/oauth2/v2.0/token", "", []string{"User.Read", "email", "openid"}},
		{"multi-tenant with explicit mode", "https://login.microsoftonline.com/common/oauth2/v2.0/token", "email", []string{"User.Read", "openid"}},
		{"single tenant", "https://login.microsoftonline.com/test/oauth2/v2.0/token", "", []string{"User.Read"}},
	}

	for _, s := range scenarios {
		t.Run(s.name, func(t *testing.T) {
			p := NewMicrosoftProvider()
			p.SetTokenURL(s.tokenURL)
			if s.mode != "" {
				p.SetExtra(map[string]any{extraIdTokenEmailClaim: s.mode})
			}

			// the repeated calls must not change the result
			for range 2 {
				parsed, err := url.Parse(p.BuildAuthURL("test_state"))
				if err != nil {
					t.Fatal(err)
				}

				scopes := strings.Fields(parsed.Query().Get("scope"))
				slices.Sort(scopes)

				if !slices.Equal(scopes, s.expected) {
					t.Fatalf("Expected scopes %v, got %v", s.expected, scopes)
				}
			}
		})
	}
}
