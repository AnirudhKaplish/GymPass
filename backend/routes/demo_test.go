package routes_test

import (
	"net/http"
	"testing"

	"gympass/backend/config"
	"gympass/backend/database"
)

func TestDemoSignInIsHiddenByDefault(t *testing.T) {
	r := setup(t)
	for _, path := range []string{"/api/auth/demo", "/api/owner/demo"} {
		if code, _ := call(t, r, "POST", path, "", nil); code != http.StatusNotFound {
			t.Errorf("%s without DEMO_MODE: got %d, want 404", path, code)
		}
	}
}

func TestDemoSignIn(t *testing.T) {
	r := setup(t)
	config.AppConfig.DevMode = false
	config.AppConfig.DemoMode = true
	config.AppConfig.SeedDemoData = true
	database.SeedDatabase()

	code, out := call(t, r, "POST", "/api/auth/demo", "", nil)
	if code != http.StatusOK {
		t.Fatalf("member demo sign-in: %d %v", code, out)
	}
	code, dash := call(t, r, "GET", "/api/user/dashboard", out.(J)["token"].(string), nil)
	if code != http.StatusOK || len(dash.(J)["memberships"].([]interface{})) != 1 || len(dash.(J)["sessions"].([]interface{})) != 3 {
		t.Fatalf("member dashboard: %d %v", code, dash)
	}

	code, out = call(t, r, "POST", "/api/owner/demo", "", nil)
	if code != http.StatusOK {
		t.Fatalf("owner demo sign-in: %d %v", code, out)
	}
	if code, out = call(t, r, "GET", "/api/owner/gyms/1/dashboard", out.(J)["token"].(string), nil); code != http.StatusOK {
		t.Fatalf("owner dashboard: %d %v", code, out)
	}

	// Demo mode must not let anyone in with a made-up code, the way DEV_MODE does.
	code, _ = call(t, r, "POST", "/api/auth/verify-otp", "", J{"phone": "9876543210", "otp": "123456"})
	if code != http.StatusUnauthorized {
		t.Errorf("made-up code in demo mode: got %d, want 401", code)
	}
}
