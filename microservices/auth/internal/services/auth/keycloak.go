package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"sla/microservices/auth/internal/models"
	"strings"
	"time"
)

const oidc = "http://keycloak:8080/realms/sla/protocol/openid-connect/"

var kc = &http.Client{Timeout: 3500 * time.Millisecond}

func exchange(ctx context.Context, path string, params url.Values, out any) bool {
	req, _ := http.NewRequestWithContext(ctx, "POST", oidc+path, strings.NewReader(params.Encode()))
	req.SetBasicAuth("sla-api", os.Getenv("KC_SECRET"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, e := kc.Do(req)
	if e != nil {
		return false
	}
	defer res.Body.Close()
	return res.StatusCode == 200 && json.NewDecoder(res.Body).Decode(out) == nil
}
func Verify(ctx context.Context, header string) (models.Identity, int) {
	var id models.Identity
	token, ok := strings.CutPrefix(header, "Bearer ")
	if !ok || token == "" {
		return id, 401
	}
	var data struct {
		Active             bool
		Sub, Iss, Azp, Typ string
		Aud                any
		Exp                int64
		Access             struct{ Roles []string } `json:"realm_access"`
	}
	if !exchange(ctx, "token/introspect", url.Values{"token": {token}}, &data) {
		return id, 503
	}
	audience := data.Aud == "sla-api"
	if list, ok := data.Aud.([]any); ok {
		for _, v := range list {
			if v == "sla-api" {
				audience = true
			}
		}
	}
	if !data.Active || !audience || data.Iss != os.Getenv("KC_ISSUER") || data.Typ != "Bearer" || data.Exp <= time.Now().Unix() || data.Sub == "" || (data.Azp != "sla-web" && data.Azp != "sla-android") {
		return id, 401
	}
	for _, r := range data.Access.Roles {
		if r == "admin" || r == "dispatcher" || r == "engineer" {
			if id.Role != "" {
				return id, 403
			}
			id = models.Identity{ID: data.Sub, Role: r}
		}
	}
	if id.Role == "" || data.Azp == "sla-android" && id.Role != "engineer" {
		return id, 403
	}
	return id, 200
}

type Employee struct {
	ID, Username, FirstName, LastName string
	Enabled                           bool
}

func Engineers(ctx context.Context, header string) ([]Employee, bool) {
	req, _ := http.NewRequestWithContext(ctx, "GET", "http://keycloak:8080/admin/realms/sla/roles/engineer/users?max=1000", nil)
	req.Header.Set("Authorization", header)
	res, e := kc.Do(req)
	if e != nil {
		return nil, false
	}
	defer res.Body.Close()
	var people []Employee
	if res.StatusCode != 200 || json.NewDecoder(res.Body).Decode(&people) != nil {
		return nil, false
	}
	result := []Employee{}
	for _, p := range people {
		if p.Enabled {
			result = append(result, p)
		}
	}
	return result, true
}
