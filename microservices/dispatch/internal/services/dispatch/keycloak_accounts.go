package dispatch

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/mail"
	"net/url"
	"path"
	"regexp"
	"strings"
	"time"

	"sla/microservices/dispatch/internal/models"
)

var (
	AccountExists      = errors.New("keycloak account exists")
	AccountForbidden   = errors.New("keycloak account management forbidden")
	accountUnavailable = errors.New("keycloak account management unavailable")
	usernamePattern    = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]{2,63}$`)
	userIDPattern      = regexp.MustCompile(`^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$`)
	accountClient      = &http.Client{Timeout: 2500 * time.Millisecond}
)

const adminRealm = "http://keycloak:8080/admin/realms/sla"

// CreateResource creates the Keycloak account when requested and binds it using its subject UUID.
func (s Service) CreateResource(ctx context.Context, c models.Catalog, bearer string) (string, error) {
	if c.Account == nil {
		return s.Resources.Create(ctx, c)
	}
	if c.Kind != "engineer" || c.Employee != "" {
		return "", models.Invalid
	}
	if !strings.HasPrefix(bearer, "Bearer ") {
		return "", AccountForbidden
	}
	account := *c.Account
	account.Username = strings.TrimSpace(account.Username)
	account.Email = strings.TrimSpace(account.Email)
	email, e := mail.ParseAddress(account.Email)
	names := strings.Fields(c.Name)
	if !usernamePattern.MatchString(account.Username) || e != nil || email.Address != account.Email || len(account.Email) > 254 ||
		len(account.Password) < 12 || len(account.Password) > 128 || len(names) < 2 || !userIDPattern.MatchString(c.Branch) {
		return "", models.Invalid
	}
	var role struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	_, e = accountRequest(ctx, bearer, http.MethodGet, "/roles/engineer", nil, http.StatusOK, &role)
	if e != nil {
		return "", e
	}
	if role.ID == "" || role.Name != "engineer" {
		return "", accountUnavailable
	}

	location, e := accountRequest(ctx, bearer, http.MethodPost, "/users", map[string]any{
		"username": account.Username, "email": account.Email,
		"firstName": strings.Join(names[1:], " "), "lastName": names[0], "enabled": false,
		"requiredActions": []string{"UPDATE_PASSWORD"},
		"credentials":     []map[string]any{{"type": "password", "value": account.Password, "temporary": true}},
	}, http.StatusCreated, nil)
	if e != nil {
		return "", e
	}
	resource, e := url.Parse(location)
	if e != nil {
		return "", accountUnavailable
	}
	id := path.Base(resource.Path)
	if !userIDPattern.MatchString(id) {
		return "", accountUnavailable
	}
	userPath := "/users/" + id
	keep := false
	defer func() {
		if keep {
			return
		}
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
		defer cancel()
		if _, err := accountRequest(cleanup, bearer, http.MethodDelete, userPath, nil, http.StatusNoContent, nil); err != nil {
			log.Printf("Keycloak rollback could not delete account %s", id)
		}
	}()
	if _, e = accountRequest(ctx, bearer, http.MethodPost, userPath+"/role-mappings/realm", []any{role}, http.StatusNoContent, nil); e != nil {
		return "", e
	}
	if _, e = accountRequest(ctx, bearer, http.MethodPut, userPath, map[string]bool{"enabled": true}, http.StatusNoContent, nil); e != nil {
		return "", e
	}

	c.Employee = id
	c.Account = nil
	engineer, e := s.Resources.Create(ctx, c)
	keep = e == nil
	return engineer, e
}

func accountRequest(ctx context.Context, bearer, method, endpoint string, body any, expected int, output any) (string, error) {
	var data []byte
	if body != nil {
		var err error
		data, err = json.Marshal(body)
		if err != nil {
			return "", err
		}
	}
	req, err := http.NewRequestWithContext(ctx, method, adminRealm+endpoint, bytes.NewReader(data))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", bearer)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := accountClient.Do(req)
	if err != nil {
		return "", accountUnavailable
	}
	defer res.Body.Close()
	switch res.StatusCode {
	case expected:
		if output != nil && json.NewDecoder(res.Body).Decode(output) != nil {
			return "", accountUnavailable
		}
		return res.Header.Get("Location"), nil
	case http.StatusBadRequest:
		return "", models.Invalid
	case http.StatusConflict:
		return "", AccountExists
	case http.StatusForbidden, http.StatusUnauthorized:
		return "", AccountForbidden
	default:
		return "", accountUnavailable
	}
}
