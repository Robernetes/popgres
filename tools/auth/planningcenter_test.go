package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"golang.org/x/oauth2"
)

func TestPlanningcenterFetchAuthUser(t *testing.T) {
	status := "active"

	server := httptest.NewServer(http.HandlerFunc(func(res http.ResponseWriter, req *http.Request) {
		_, _ = res.Write([]byte(`{"data":{"type":"Person","id":"123","attributes":{"status":"` + status + `","name":"test_name","avatar":"test_avatar"}}}`))
	}))
	defer server.Close()

	p := NewPlanningcenterProvider()
	p.SetUserInfoURL(server.URL)

	user, err := p.FetchAuthUser(&oauth2.Token{AccessToken: "test"})
	if err != nil {
		t.Fatal(err)
	}

	if user.Id != "123" || user.Name != "test_name" || user.AvatarURL != "test_avatar" {
		t.Fatalf("Unexpected user %v", user)
	}

	status = "inactive"
	if _, err := p.FetchAuthUser(&oauth2.Token{AccessToken: "test"}); err == nil {
		t.Fatal("Expected an error for an inactive user")
	}
}
