package httpapi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"mini-erp/backend/seeders"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCookieActionsAcrossDevelopmentOriginsPostgres(t *testing.T) {
	db, _, _, _ := setup(t)
	t.Setenv("WEB_ORIGIN", "http://192.168.1.34:3001")
	t.Setenv("WEB_ALLOWED_ORIGINS", "http://localhost:3001,http://127.0.0.1:3001")
	router := New(db)
	request := func(method, path, origin string, cookie *http.Cookie, body any, status int) *httptest.ResponseRecorder {
		t.Helper()
		encoded, _ := json.Marshal(body)
		req := httptest.NewRequest(method, "/api/v1"+path, bytes.NewReader(encoded))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", origin)
		if cookie != nil {
			req.AddCookie(cookie)
		}
		out := httptest.NewRecorder()
		router.ServeHTTP(out, req)
		if out.Code != status {
			t.Fatalf("%s %s from %s: got %d want %d: %s", method, path, origin, out.Code, status, out.Body.String())
		}
		return out
	}
	for i, origin := range []string{"http://localhost:3001", "http://127.0.0.1:3001", "http://192.168.1.34:3001"} {
		login := request("POST", "/auth/login", origin, nil, map[string]string{"username": seeders.InitialAdminUsername, "password": seeders.InitialAdminPassword}, 200)
		var cookie *http.Cookie
		for _, value := range login.Result().Cookies() {
			if value.Name == "session" {
				cookie = value
			}
		}
		if cookie == nil {
			t.Fatal("login cookie missing")
		}
		request("GET", "/me", origin, cookie, nil, 200)
		username := fmt.Sprintf("origin_staff_%d", i)
		created := request("POST", "/admin/users", origin, cookie, map[string]any{"name": "Test Origin", "username": username, "password": "OriginTestPassword123!", "role_ids": []int{}, "permission_ids": []int{}}, 201)
		var row struct{ Data struct{ ID uint } }
		if err := json.Unmarshal(created.Body.Bytes(), &row); err != nil {
			t.Fatal(err)
		}
		path := fmt.Sprintf("/admin/users/%d", row.Data.ID)
		request("PATCH", path, origin, cookie, map[string]any{"name": "Updated Origin"}, 200)
		request("PUT", path+"/access", origin, cookie, map[string]any{"role_ids": []int{}, "permission_ids": []int{}}, 200)
		request("DELETE", path, "http://untrusted.invalid", cookie, nil, 403)
		request("DELETE", path, "", cookie, nil, 403)
		staffLogin := request("POST", "/auth/login", origin, nil, map[string]string{"username": username, "password": "OriginTestPassword123!"}, 200)
		var staffCookie *http.Cookie
		for _, value := range staffLogin.Result().Cookies() {
			if value.Name == "session" {
				staffCookie = value
			}
		}
		if staffCookie == nil {
			t.Fatal("staff login cookie missing")
		}
		request("POST", "/admin/users", origin, staffCookie, map[string]string{"name": "Forbidden"}, 403)
		request("POST", "/auth/logout", origin, staffCookie, map[string]any{}, 204)
		request("DELETE", path, origin, cookie, nil, 204)
		logout := request("POST", "/auth/logout", origin, cookie, map[string]any{}, 204)
		cleared := false
		for _, value := range logout.Result().Cookies() {
			if value.Name == "session" && value.MaxAge < 0 {
				cleared = true
			}
		}
		if !cleared {
			t.Fatal("logout did not clear session cookie")
		}
	}
}
