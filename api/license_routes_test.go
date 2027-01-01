package api

// Тест permit-защиты маршрутов invest (specs/010 US3): все 10 POST под
// guard, /health открыт, probe отвечает.

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	sdk "github.com/madnikulin50/pnp-agent-sdk"
)

func TestInvestLicenseRoutesGuarded(t *testing.T) {
	t.Setenv("AGENT_LICENSE_REQUIRED", "true")
	t.Setenv("AGENT_SHARED_SECRET", "invest-test-secret")

	h := &Handler{}
	r := chi.NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			defer func() {
				if rec := recover(); rec != nil {
					w.WriteHeader(http.StatusTeapot)
				}
			}()
			next.ServeHTTP(w, req)
		})
	})
	h.Mount(r)

	posts := []string{
		"/recalculate-evm", "/critical-path", "/alerts", "/submit-approval",
		"/decide-approval", "/escalate-approval", "/simulate-rfc",
		"/approve-rfc", "/reject-rfc", "/clone-wbs",
	}
	for _, p := range posts {
		req := httptest.NewRequest(http.MethodPost, p, nil)
		rr := httptest.NewRecorder()
		r.ServeHTTP(rr, req)
		if rr.Code != http.StatusForbidden {
			t.Fatalf("%s without permit: %d", p, rr.Code)
		}
	}

	// /health открыт.
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)
	if rr.Code == http.StatusForbidden {
		t.Fatal("health must be open")
	}

	// Probe без permit → 403.
	req = httptest.NewRequest(http.MethodPost, "/license-lease/verify", nil)
	rr = httptest.NewRecorder()
	r.ServeHTTP(rr, req)
	if rr.Code != http.StatusForbidden {
		t.Fatalf("probe without permit: %d", rr.Code)
	}
	_ = sdk.LicenseLeaseHeader
}
