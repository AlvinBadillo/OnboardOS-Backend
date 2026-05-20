package remote_smoke

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"
)

const (
	demoPassword        = "DemoUser123!"
	demoClientID        = "90000000-0000-0000-0000-000000000001"
	demoClientName      = "Demo Northstar Clinic"
	demoManagerUserID   = "90000000-0000-0000-0000-000000000102"
	demoClientAdminID   = "90000000-0000-0000-0000-000000000103"
	demoClientMemberID  = "90000000-0000-0000-0000-000000000104"
	defaultHTTPTimeout  = 15 * time.Second
	defaultSoftBudgetMS = 2000
)

type credentials struct {
	email    string
	password string
}

type config struct {
	baseURL string
	roles   map[string]credentials
}

type apiClient struct {
	baseURL string
	http    *http.Client
}

type apiResponse struct {
	status   int
	body     []byte
	duration time.Duration
	headers  http.Header
}

type session struct {
	role  string
	token string
	user  remoteUser
}

type loginResponse struct {
	User      remoteUser `json:"user"`
	Token     string     `json:"token"`
	ExpiresAt string     `json:"expires_at"`
}

type remoteUser struct {
	UserID   string   `json:"user_id"`
	Name     string   `json:"name"`
	Email    string   `json:"email"`
	IsActive bool     `json:"is_active"`
	ClientID *string  `json:"client_id"`
	Roles    []string `json:"roles"`
}

func TestRemoteHealthAndDatabase(t *testing.T) {
	api := newAPIClient(t)
	ctx := testContext(t)

	var health map[string]any
	resp := api.get(ctx, t, "/health", "")
	requireStatus(t, resp, http.StatusOK)
	decodeJSON(t, resp.body, &health)
	requireStringField(t, health, "status", "ok")
	logEvidence(t, resp, "service liveness check passed")

	var db map[string]any
	resp = api.get(ctx, t, "/db-check", "")
	requireStatus(t, resp, http.StatusOK)
	decodeJSON(t, resp.body, &db)
	requireStringField(t, db, "db", "up")
	logEvidence(t, resp, "database connectivity check passed")
}

func TestRemoteAuthenticationAndRoleClaims(t *testing.T) {
	api := newAPIClient(t)
	cfg := loadConfig(t)
	ctx := testContext(t)

	expectedRoles := map[string]string{
		"admin":         "medido_admin",
		"manager":       "medido_onboarding_manager",
		"client_admin":  "client_admin",
		"client_member": "client_member",
	}

	expectedUserIDs := map[string]string{
		"manager":       demoManagerUserID,
		"client_admin":  demoClientAdminID,
		"client_member": demoClientMemberID,
	}

	for role, expectedRole := range expectedRoles {
		role := role
		expectedRole := expectedRole
		t.Run(role, func(t *testing.T) {
			s := api.login(ctx, t, role, cfg.roles[role])
			if s.token == "" {
				t.Fatalf("%s login returned an empty token", role)
			}
			if !s.user.IsActive {
				t.Fatalf("%s login returned inactive user %q", role, s.user.Email)
			}
			if !contains(s.user.Roles, expectedRole) {
				t.Fatalf("%s user roles = %v, want %q", role, s.user.Roles, expectedRole)
			}
			if expectedID := expectedUserIDs[role]; expectedID != "" && s.user.UserID != expectedID {
				t.Fatalf("%s user_id = %q, want %q", role, s.user.UserID, expectedID)
			}
			if strings.HasPrefix(role, "client_") {
				if s.user.ClientID == nil || *s.user.ClientID != demoClientID {
					t.Fatalf("%s client_id = %v, want %q", role, s.user.ClientID, demoClientID)
				}
			}

			var me remoteUser
			resp := api.get(ctx, t, "/auth/me", s.token)
			requireStatus(t, resp, http.StatusOK)
			decodeJSON(t, resp.body, &me)
			if me.UserID != s.user.UserID {
				t.Fatalf("/auth/me user_id = %q, want login user_id %q", me.UserID, s.user.UserID)
			}
			logEvidence(t, resp, fmt.Sprintf("%s bearer token resolves through /auth/me", role))
		})
	}
}

func TestRemoteAdminReadContracts(t *testing.T) {
	api := newAPIClient(t)
	cfg := loadConfig(t)
	ctx := testContext(t)
	admin := api.login(ctx, t, "admin", cfg.roles["admin"])

	checks := []struct {
		name     string
		path     string
		minItems int
	}{
		{name: "clients", path: "/clients?limit=10&offset=0", minItems: 1},
		{name: "users", path: "/users?limit=10&offset=0", minItems: 4},
		{name: "onboarding_templates", path: "/onboarding-templates?limit=10&offset=0", minItems: 0},
		{name: "phase_templates", path: "/phase-templates", minItems: 0},
		{name: "step_templates", path: "/step-templates", minItems: 0},
		{name: "onboarding_instances", path: "/onboarding-instances?limit=10&offset=0", minItems: 0},
	}

	for _, check := range checks {
		check := check
		t.Run(check.name, func(t *testing.T) {
			var records []map[string]any
			resp := api.get(ctx, t, check.path, admin.token)
			requireStatus(t, resp, http.StatusOK)
			decodeJSON(t, resp.body, &records)
			if len(records) < check.minItems {
				t.Fatalf("%s returned %d item(s), want at least %d", check.path, len(records), check.minItems)
			}
			logEvidence(t, resp, fmt.Sprintf("%s returned %d item(s)", check.name, len(records)))
		})
	}
}

func TestRemoteDemoSeedAndScopedClientAccess(t *testing.T) {
	api := newAPIClient(t)
	cfg := loadConfig(t)
	ctx := testContext(t)

	admin := api.login(ctx, t, "admin", cfg.roles["admin"])
	manager := api.login(ctx, t, "manager", cfg.roles["manager"])
	clientAdmin := api.login(ctx, t, "client_admin", cfg.roles["client_admin"])
	clientMember := api.login(ctx, t, "client_member", cfg.roles["client_member"])

	var clients []map[string]any
	resp := api.get(ctx, t, "/clients?search="+url.QueryEscape(demoClientName)+"&limit=5&offset=0", admin.token)
	requireStatus(t, resp, http.StatusOK)
	decodeJSON(t, resp.body, &clients)
	if !arrayContainsField(clients, "client_id", demoClientID) {
		t.Fatalf("admin client search did not return seeded client %q; response=%s", demoClientID, string(resp.body))
	}
	logEvidence(t, resp, "admin can discover the seeded demo client by search")

	for _, s := range []session{admin, manager, clientAdmin, clientMember} {
		s := s
		t.Run(s.role+"_can_read_seeded_client", func(t *testing.T) {
			var client map[string]any
			resp := api.get(ctx, t, "/clients/"+demoClientID, s.token)
			requireStatus(t, resp, http.StatusOK)
			decodeJSON(t, resp.body, &client)
			requireStringField(t, client, "client_id", demoClientID)
			requireStringField(t, client, "name", demoClientName)
			requireStringField(t, client, "onboarding_manager_user_id", demoManagerUserID)
			logEvidence(t, resp, s.role+" can read the seeded client through scoped access")
		})
	}
}

func TestRemotePrefixedRouteParity(t *testing.T) {
	api := newAPIClient(t)
	cfg := loadConfig(t)
	ctx := testContext(t)

	var login loginResponse
	resp := api.post(ctx, t, "/api/backend/auth/login", "", map[string]string{
		"email":    cfg.roles["admin"].email,
		"password": cfg.roles["admin"].password,
	})
	requireStatus(t, resp, http.StatusOK)
	decodeJSON(t, resp.body, &login)
	if login.Token == "" {
		t.Fatalf("prefixed login returned empty token; response=%s", string(resp.body))
	}
	logEvidence(t, resp, "prefixed /api/backend auth login works")

	var me remoteUser
	resp = api.get(ctx, t, "/api/backend/auth/me", login.Token)
	requireStatus(t, resp, http.StatusOK)
	decodeJSON(t, resp.body, &me)
	if me.UserID != login.User.UserID {
		t.Fatalf("prefixed /auth/me user_id = %q, want %q", me.UserID, login.User.UserID)
	}
	logEvidence(t, resp, "prefixed /api/backend protected auth works")

	var clients []map[string]any
	resp = api.get(ctx, t, "/api/backend/clients?search="+url.QueryEscape(demoClientName)+"&limit=5&offset=0", login.Token)
	requireStatus(t, resp, http.StatusOK)
	decodeJSON(t, resp.body, &clients)
	if !arrayContainsField(clients, "client_id", demoClientID) {
		t.Fatalf("prefixed client search did not return demo client; response=%s", string(resp.body))
	}
	logEvidence(t, resp, "prefixed /api/backend client route mirrors direct backend route")
}

func TestRemoteValidationAndNotFoundContracts(t *testing.T) {
	api := newAPIClient(t)
	cfg := loadConfig(t)
	ctx := testContext(t)
	admin := api.login(ctx, t, "admin", cfg.roles["admin"])

	checks := []struct {
		name string
		path string
		want int
	}{
		{name: "clients_invalid_limit", path: "/clients?limit=not-a-number", want: http.StatusBadRequest},
		{name: "users_invalid_offset", path: "/users?offset=not-a-number", want: http.StatusBadRequest},
		{name: "onboarding_instances_invalid_limit", path: "/onboarding-instances?limit=not-a-number", want: http.StatusBadRequest},
		{name: "missing_client_id", path: "/clients/00000000-0000-0000-0000-000000000000", want: http.StatusNotFound},
		{name: "missing_template_id", path: "/onboarding-templates/00000000-0000-0000-0000-000000000000", want: http.StatusNotFound},
		{name: "missing_user_id", path: "/users/00000000-0000-0000-0000-000000000000", want: http.StatusNotFound},
	}

	for _, check := range checks {
		check := check
		t.Run(check.name, func(t *testing.T) {
			resp := api.get(ctx, t, check.path, admin.token)
			requireStatus(t, resp, check.want)
			logEvidence(t, resp, check.name+" returned expected HTTP contract")
		})
	}
}

func TestRemoteBusinessRuleReadinessContracts(t *testing.T) {
	api := newAPIClient(t)
	cfg := loadConfig(t)
	ctx := testContext(t)
	admin := api.login(ctx, t, "admin", cfg.roles["admin"])
	manager := api.login(ctx, t, "manager", cfg.roles["manager"])

	t.Run("duplicate_client_requires_confirmation", func(t *testing.T) {
		body := map[string]any{
			"name":                  demoClientName,
			"business_email":        "demo.northstar@demo.onboardos.example",
			"primary_contact_name":  "Remote Smoke Duplicate",
			"primary_contact_email": "remote-smoke-duplicate@example.com",
			"phone_number":          "+1 787 555 0201",
			"country_region":        "PR",
		}
		var conflict map[string]any
		resp := api.post(ctx, t, "/clients", admin.token, body)
		requireStatus(t, resp, http.StatusConflict)
		decodeJSON(t, resp.body, &conflict)
		if conflict["requires_confirmation"] != true {
			t.Fatalf("duplicate response requires_confirmation = %#v, want true; body=%s", conflict["requires_confirmation"], string(resp.body))
		}
		logEvidence(t, resp, "duplicate client creation requires explicit confirmation")
	})

	t.Run("invalid_user_email_rejected", func(t *testing.T) {
		resp := api.post(ctx, t, "/users", admin.token, map[string]any{
			"name":  "Remote Smoke Invalid Email",
			"email": "not-an-email",
			"roles": []string{"client_member"},
		})
		requireStatus(t, resp, http.StatusBadRequest)
		logEvidence(t, resp, "invalid user email is rejected")
	})

	t.Run("manager_cannot_create_admin_user", func(t *testing.T) {
		resp := api.post(ctx, t, "/users", manager.token, map[string]any{
			"name":  "Remote Smoke Forbidden Admin",
			"email": "remote-smoke-forbidden-admin@example.com",
			"roles": []string{"medido_admin"},
		})
		requireStatus(t, resp, http.StatusForbidden)
		logEvidence(t, resp, "onboarding manager cannot create medido_admin users")
	})

	t.Run("manager_assigned_client_filter_returns_demo_client", func(t *testing.T) {
		var clients []map[string]any
		resp := api.get(ctx, t, "/clients?assignment=assigned&limit=20&offset=0", manager.token)
		requireStatus(t, resp, http.StatusOK)
		decodeJSON(t, resp.body, &clients)
		if !arrayContainsField(clients, "client_id", demoClientID) {
			t.Fatalf("assigned manager client list did not include demo client; response=%s", string(resp.body))
		}
		logEvidence(t, resp, "assigned manager client filter includes scoped demo client")
	})
}

func TestRemoteRBACDenials(t *testing.T) {
	api := newAPIClient(t)
	cfg := loadConfig(t)
	ctx := testContext(t)
	clientAdmin := api.login(ctx, t, "client_admin", cfg.roles["client_admin"])
	clientMember := api.login(ctx, t, "client_member", cfg.roles["client_member"])

	t.Run("missing_token_rejected", func(t *testing.T) {
		resp := api.get(ctx, t, "/auth/me", "")
		requireStatus(t, resp, http.StatusUnauthorized)
		logEvidence(t, resp, "protected route rejects missing token")
	})

	t.Run("invalid_token_rejected", func(t *testing.T) {
		resp := api.get(ctx, t, "/auth/me", "not-a-valid-jwt")
		requireStatus(t, resp, http.StatusUnauthorized)
		logEvidence(t, resp, "protected route rejects invalid bearer token")
	})

	denials := []struct {
		name  string
		path  string
		token string
	}{
		{name: "client_member_cannot_list_all_clients", path: "/clients?limit=1&offset=0", token: clientMember.token},
		{name: "client_admin_cannot_list_templates", path: "/onboarding-templates?limit=1&offset=0", token: clientAdmin.token},
		{name: "client_member_cannot_list_templates", path: "/onboarding-templates?limit=1&offset=0", token: clientMember.token},
		{name: "client_admin_cannot_list_phase_templates", path: "/phase-templates", token: clientAdmin.token},
		{name: "client_admin_cannot_list_step_templates", path: "/step-templates", token: clientAdmin.token},
	}

	for _, denial := range denials {
		denial := denial
		t.Run(denial.name, func(t *testing.T) {
			resp := api.get(ctx, t, denial.path, denial.token)
			requireStatus(t, resp, http.StatusForbidden)
			logEvidence(t, resp, denial.name+" returned 403 as expected")
		})
	}

	t.Run("client_member_can_only_list_users_with_own_client_filter", func(t *testing.T) {
		resp := api.get(ctx, t, "/users?limit=5&offset=0", clientMember.token)
		requireStatus(t, resp, http.StatusForbidden)
		logEvidence(t, resp, "client member user list without client filter is denied")

		var users []map[string]any
		resp = api.get(ctx, t, "/users?client_id="+demoClientID+"&limit=10&offset=0", clientMember.token)
		requireStatus(t, resp, http.StatusOK)
		decodeJSON(t, resp.body, &users)
		if !arrayContainsField(users, "user_id", demoClientMemberID) {
			t.Fatalf("client-scoped user list did not include demo client member; response=%s", string(resp.body))
		}
		logEvidence(t, resp, fmt.Sprintf("client member can list %d user(s) when scoped to own client", len(users)))
	})

	t.Run("client_member_cannot_create_client", func(t *testing.T) {
		body := map[string]any{
			"name":                  "Remote Smoke Forbidden Client",
			"business_email":        "remote-smoke-forbidden@example.com",
			"primary_contact_name":  "Remote Smoke",
			"primary_contact_email": "remote-smoke-contact@example.com",
			"phone_number":          "+1 787 555 0199",
			"country_region":        "PR",
		}
		resp := api.post(ctx, t, "/clients", clientMember.token, body)
		requireStatus(t, resp, http.StatusForbidden)
		logEvidence(t, resp, "client member create-client mutation is blocked before persistence")
	})
}

func TestRemoteOptInUserLifecycleMutation(t *testing.T) {
	if strings.TrimSpace(os.Getenv("REMOTE_SMOKE_MUTATIONS")) != "1" {
		t.Skip("set REMOTE_SMOKE_MUTATIONS=1 to run opt-in deployed mutation checks")
	}

	api := newAPIClient(t)
	cfg := loadConfig(t)
	ctx := testContext(t)
	admin := api.login(ctx, t, "admin", cfg.roles["admin"])

	email := fmt.Sprintf("remote-smoke-%d@example.com", time.Now().UnixNano())
	password := "RemoteSmoke123!"
	var created remoteUser
	resp := api.post(ctx, t, "/users", admin.token, map[string]any{
		"name":      "Remote Smoke Disposable User",
		"email":     email,
		"password":  password,
		"is_active": true,
		"client_id": demoClientID,
		"roles":     []string{"client_member"},
	})
	requireStatus(t, resp, http.StatusCreated)
	decodeJSON(t, resp.body, &created)
	if created.UserID == "" {
		t.Fatalf("created user has empty user_id; response=%s", string(resp.body))
	}
	if created.Email != email || !contains(created.Roles, "client_member") {
		t.Fatalf("created user = %+v, want email %q with client_member role", created, email)
	}
	logEvidence(t, resp, "admin can create a disposable client_member user")

	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), defaultHTTPTimeout)
		defer cancel()
		cleanupResp := api.delete(cleanupCtx, t, "/users/"+created.UserID, admin.token, map[string]any{
			"reason": "remote smoke cleanup",
		})
		if cleanupResp.status != http.StatusOK && cleanupResp.status != http.StatusNotFound {
			t.Fatalf("cleanup delete user status = %d, want 200 or 404; body=%s", cleanupResp.status, string(cleanupResp.body))
		}
	})

	var users []map[string]any
	resp = api.get(ctx, t, "/users?search="+url.QueryEscape(email)+"&limit=5&offset=0", admin.token)
	requireStatus(t, resp, http.StatusOK)
	decodeJSON(t, resp.body, &users)
	if !arrayContainsField(users, "user_id", created.UserID) {
		t.Fatalf("user search did not find disposable user %q; response=%s", created.UserID, string(resp.body))
	}
	logEvidence(t, resp, "created disposable user is searchable")

	disposableSession := api.login(ctx, t, "disposable_client_member", credentials{email: email, password: password})
	if disposableSession.user.UserID != created.UserID {
		t.Fatalf("disposable login user_id = %q, want %q", disposableSession.user.UserID, created.UserID)
	}
	resp = api.get(ctx, t, "/auth/me", disposableSession.token)
	requireStatus(t, resp, http.StatusOK)
	logEvidence(t, resp, "disposable user can authenticate before cleanup")
}

func newAPIClient(t *testing.T) *apiClient {
	t.Helper()
	cfg := loadConfig(t)
	return &apiClient{
		baseURL: cfg.baseURL,
		http: &http.Client{
			Timeout: defaultHTTPTimeout,
		},
	}
}

func loadConfig(t *testing.T) config {
	t.Helper()
	baseURL := strings.TrimSpace(firstEnv("REMOTE_API_BASE_URL", "DEPLOYED_API_BASE_URL", "API_BASE_URL"))
	if baseURL == "" {
		t.Skip("set REMOTE_API_BASE_URL, DEPLOYED_API_BASE_URL, or API_BASE_URL to run deployed backend smoke tests")
	}
	baseURL = strings.TrimRight(baseURL, "/")

	return config{
		baseURL: baseURL,
		roles: map[string]credentials{
			"admin": {
				email:    firstEnvDefault("demo.admin@demo.onboardos.example", "REMOTE_ADMIN_EMAIL", "REMOTE_MEDIDO_ADMIN_EMAIL"),
				password: firstEnvDefault(demoPassword, "REMOTE_ADMIN_PASSWORD", "REMOTE_MEDIDO_ADMIN_PASSWORD", "REMOTE_DEMO_PASSWORD"),
			},
			"manager": {
				email:    firstEnvDefault("demo.manager@demo.onboardos.example", "REMOTE_MANAGER_EMAIL", "REMOTE_MEDIDO_ONBOARDING_MANAGER_EMAIL"),
				password: firstEnvDefault(demoPassword, "REMOTE_MANAGER_PASSWORD", "REMOTE_MEDIDO_ONBOARDING_MANAGER_PASSWORD", "REMOTE_DEMO_PASSWORD"),
			},
			"client_admin": {
				email:    firstEnvDefault("demo.client.admin@demo.onboardos.example", "REMOTE_CLIENT_ADMIN_EMAIL"),
				password: firstEnvDefault(demoPassword, "REMOTE_CLIENT_ADMIN_PASSWORD", "REMOTE_DEMO_PASSWORD"),
			},
			"client_member": {
				email:    firstEnvDefault("demo.client.member@demo.onboardos.example", "REMOTE_CLIENT_MEMBER_EMAIL"),
				password: firstEnvDefault(demoPassword, "REMOTE_CLIENT_MEMBER_PASSWORD", "REMOTE_DEMO_PASSWORD"),
			},
		},
	}
}

func (a *apiClient) login(ctx context.Context, t *testing.T, role string, creds credentials) session {
	t.Helper()
	var out loginResponse
	resp := a.post(ctx, t, "/auth/login", "", map[string]string{
		"email":    creds.email,
		"password": creds.password,
	})
	requireStatus(t, resp, http.StatusOK)
	decodeJSON(t, resp.body, &out)
	if out.Token == "" {
		t.Fatalf("%s login returned empty token; response=%s", role, string(resp.body))
	}
	if !strings.EqualFold(out.User.Email, creds.email) {
		t.Fatalf("%s login returned email %q, want %q", role, out.User.Email, creds.email)
	}
	logEvidence(t, resp, role+" login succeeded")
	return session{role: role, token: out.Token, user: out.User}
}

func (a *apiClient) get(ctx context.Context, t *testing.T, path string, token string) apiResponse {
	t.Helper()
	return a.do(ctx, t, http.MethodGet, path, token, nil)
}

func (a *apiClient) post(ctx context.Context, t *testing.T, path string, token string, body any) apiResponse {
	t.Helper()
	return a.do(ctx, t, http.MethodPost, path, token, body)
}

func (a *apiClient) delete(ctx context.Context, t *testing.T, path string, token string, body any) apiResponse {
	t.Helper()
	return a.do(ctx, t, http.MethodDelete, path, token, body)
}

func (a *apiClient) do(ctx context.Context, t *testing.T, method string, path string, token string, body any) apiResponse {
	t.Helper()
	var payload io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal request body: %v", err)
		}
		payload = bytes.NewReader(raw)
	}

	req, err := http.NewRequestWithContext(ctx, method, joinURL(a.baseURL, path), payload)
	if err != nil {
		t.Fatalf("build request: %v", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	start := time.Now()
	res, err := a.http.Do(req)
	duration := time.Since(start)
	if err != nil {
		t.Fatalf("%s %s failed after %s: %v", method, path, duration.Round(time.Millisecond), err)
	}
	defer res.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		t.Fatalf("read response body: %v", err)
	}

	return apiResponse{
		status:   res.StatusCode,
		body:     raw,
		duration: duration,
		headers:  res.Header.Clone(),
	}
}

func testContext(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), defaultHTTPTimeout)
	t.Cleanup(cancel)
	return ctx
}

func requireStatus(t *testing.T, resp apiResponse, want int) {
	t.Helper()
	if resp.status != want {
		t.Fatalf("status = %d, want %d; body=%s", resp.status, want, string(resp.body))
	}
}

func decodeJSON(t *testing.T, body []byte, out any) {
	t.Helper()
	if err := json.Unmarshal(body, out); err != nil {
		t.Fatalf("decode JSON response: %v; body=%s", err, string(body))
	}
}

func requireStringField(t *testing.T, m map[string]any, field string, want string) {
	t.Helper()
	got, ok := m[field].(string)
	if !ok {
		t.Fatalf("response field %q = %#v, want string %q", field, m[field], want)
	}
	if got != want {
		t.Fatalf("response field %q = %q, want %q", field, got, want)
	}
}

func logEvidence(t *testing.T, resp apiResponse, detail string) {
	t.Helper()
	budget := remoteEndpointBudget()
	if resp.duration > budget {
		t.Logf("%s: status=%d duration=%s (above soft budget %s)", detail, resp.status, resp.duration.Round(time.Millisecond), budget)
		return
	}
	t.Logf("%s: status=%d duration=%s", detail, resp.status, resp.duration.Round(time.Millisecond))
}

func remoteEndpointBudget() time.Duration {
	raw := strings.TrimSpace(os.Getenv("REMOTE_ENDPOINT_BUDGET_MS"))
	if raw == "" {
		return time.Duration(defaultSoftBudgetMS) * time.Millisecond
	}
	var ms int
	if _, err := fmt.Sscanf(raw, "%d", &ms); err != nil || ms <= 0 {
		return time.Duration(defaultSoftBudgetMS) * time.Millisecond
	}
	return time.Duration(ms) * time.Millisecond
}

func arrayContainsField(records []map[string]any, field string, want string) bool {
	for _, record := range records {
		if got, ok := record[field].(string); ok && got == want {
			return true
		}
	}
	return false
}

func contains(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func joinURL(baseURL string, path string) string {
	if path == "" {
		return baseURL
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return strings.TrimRight(baseURL, "/") + path
}

func firstEnv(names ...string) string {
	for _, name := range names {
		if value := strings.TrimSpace(os.Getenv(name)); value != "" {
			return value
		}
	}
	return ""
}

func firstEnvDefault(fallback string, names ...string) string {
	if value := firstEnv(names...); value != "" {
		return value
	}
	return fallback
}
