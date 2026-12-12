package campus

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
)

type Actor struct {
	ID          string `json:"id"`
	Email       string `json:"email"`
	Name        string `json:"name"`
	SystemAdmin bool   `json:"-"`
}
type Engine struct {
	BaseURL, Email, Password string
	Client                   *http.Client
	mu                       sync.Mutex
	token                    string
}

func (e *Engine) request(ctx context.Context, method, path string, body io.Reader, contentType, token string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, strings.TrimRight(e.BaseURL, "/")+path, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	return e.Client.Do(req)
}
func (e *Engine) Authenticate(ctx context.Context, token string) (Actor, error) {
	var a Actor
	r, err := e.request(ctx, "GET", "/api/v1/auth/me", nil, "", token)
	if err != nil {
		return a, err
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return a, errors.New("invalid authentication")
	}
	var v struct {
		Success bool `json:"success"`
		Data    struct {
			User struct {
				ID          string `json:"id"`
				Email       string `json:"email"`
				Username    string `json:"username"`
				SystemAdmin bool   `json:"is_system_admin"`
			} `json:"user"`
		} `json:"data"`
	}
	if err = json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&v); err != nil || !v.Success || v.Data.User.ID == "" {
		return a, errors.New("invalid authentication response")
	}
	return Actor{v.Data.User.ID, v.Data.User.Email, v.Data.User.Username, v.Data.User.SystemAdmin}, nil
}
func (e *Engine) serviceToken(ctx context.Context, refresh bool) (string, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.token != "" && !refresh {
		return e.token, nil
	}
	if e.Email == "" || e.Password == "" {
		return "", errors.New("knowledge engine service credentials are not configured")
	}
	payload, _ := json.Marshal(map[string]string{"email": e.Email, "password": e.Password})
	r, err := e.request(ctx, "POST", "/api/v1/auth/login", bytes.NewReader(payload), "application/json", "")
	if err != nil {
		return "", err
	}
	defer r.Body.Close()
	var v struct {
		Success bool   `json:"success"`
		Token   string `json:"token"`
	}
	if json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&v) != nil || !v.Success || v.Token == "" {
		return "", errors.New("knowledge engine service login failed")
	}
	e.token = v.Token
	return v.Token, nil
}
func (e *Engine) JSON(ctx context.Context, method, path string, input any, output any) error {
	_, err := e.JSONStatus(ctx, method, path, input, output)
	return err
}

// JSONStatusAs behaves like JSONStatus but calls the upstream with an
// explicit bearer token instead of the engine service token. It is used for
// calls that must run with a specific user's identity (organization join).
func (e *Engine) JSONStatusAs(ctx context.Context, method, path, token string, input any, output any) (int, error) {
	var body []byte
	var err error
	if input != nil {
		body, err = json.Marshal(input)
		if err != nil {
			return 0, err
		}
	}
	r, err := e.request(ctx, method, path, bytes.NewReader(body), "application/json", token)
	if err != nil {
		return 0, err
	}
	defer r.Body.Close()
	if r.StatusCode < 200 || r.StatusCode >= 300 {
		io.Copy(io.Discard, io.LimitReader(r.Body, 1<<20))
		return r.StatusCode, fmt.Errorf("knowledge engine returned status %d", r.StatusCode)
	}
	if output == nil {
		io.Copy(io.Discard, io.LimitReader(r.Body, 1<<20))
		return r.StatusCode, nil
	}
	return r.StatusCode, json.NewDecoder(io.LimitReader(r.Body, 4<<20)).Decode(output)
}

// Login authenticates as the given user and returns an access token plus the
// active tenant id from the login response. It never touches the cached
// service token.
func (e *Engine) Login(ctx context.Context, email, password string) (token, tenantID string, err error) {
	payload, _ := json.Marshal(map[string]string{"email": email, "password": password})
	r, err := e.request(ctx, "POST", "/api/v1/auth/login", bytes.NewReader(payload), "application/json", "")
	if err != nil {
		return "", "", err
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return "", "", fmt.Errorf("login failed: status %d", r.StatusCode)
	}
	var v struct {
		Success      bool   `json:"success"`
		Token        string `json:"token"`
		ActiveTenant struct {
			ID uint64 `json:"id"`
		} `json:"active_tenant"`
		User struct {
			TenantID uint64 `json:"tenant_id"`
		} `json:"user"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&v); err != nil || !v.Success || v.Token == "" {
		return "", "", errors.New("login response invalid")
	}
	if v.ActiveTenant.ID != 0 {
		tenantID = fmt.Sprintf("%d", v.ActiveTenant.ID)
	} else if v.User.TenantID != 0 {
		tenantID = fmt.Sprintf("%d", v.User.TenantID)
	}
	return v.Token, tenantID, nil
}

// JSONStatus behaves like JSON but also returns the upstream HTTP status
// code, so callers can distinguish business rejections (e.g. password policy,
// identity conflict) from infrastructure failures.
func (e *Engine) JSONStatus(ctx context.Context, method, path string, input any, output any) (int, error) {
	token, err := e.serviceToken(ctx, false)
	if err != nil {
		return 0, err
	}
	var body []byte
	if input != nil {
		body, err = json.Marshal(input)
		if err != nil {
			return 0, err
		}
	}
	for attempt := 0; attempt < 2; attempt++ {
		r, err := e.request(ctx, method, path, bytes.NewReader(body), "application/json", token)
		if err != nil {
			return 0, err
		}
		if r.StatusCode == 401 && attempt == 0 {
			r.Body.Close()
			token, err = e.serviceToken(ctx, true)
			if err != nil {
				return 0, err
			}
			continue
		}
		defer r.Body.Close()
		if r.StatusCode < 200 || r.StatusCode >= 300 {
			return r.StatusCode, fmt.Errorf("knowledge engine returned status %d", r.StatusCode)
		}
		if output == nil {
			io.Copy(io.Discard, io.LimitReader(r.Body, 1<<20))
			return r.StatusCode, nil
		}
		return r.StatusCode, json.NewDecoder(io.LimitReader(r.Body, 4<<20)).Decode(output)
	}
	return 0, errors.New("knowledge engine authorization failed")
}
func (e *Engine) Stream(ctx context.Context, method, path string, body io.Reader, contentType string) (*http.Response, error) {
	token, err := e.serviceToken(ctx, false)
	if err != nil {
		return nil, err
	}
	r, err := e.request(ctx, method, path, body, contentType, token)
	if err != nil {
		return nil, err
	}
	if r.StatusCode == 401 {
		r.Body.Close()
		e.serviceToken(ctx, true)
		return nil, errors.New("knowledge service session refreshed; retry the request")
	}
	if r.StatusCode < 200 || r.StatusCode >= 300 {
		r.Body.Close()
		return nil, fmt.Errorf("knowledge engine returned status %d", r.StatusCode)
	}
	return r, nil
}
