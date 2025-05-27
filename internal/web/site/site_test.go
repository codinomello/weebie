package site

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPublicRoutes(t *testing.T) {
	mux := http.NewServeMux()
	Register(mux)
	for _, tc := range []struct {
		path   string
		status int
	}{
		{"/", http.StatusOK},
		{"/about", http.StatusOK},
		{"/explore", http.StatusOK},
		{"/project", http.StatusOK},
		{"/ods", http.StatusOK},
		{"/signin", http.StatusOK},
		{"/signup", http.StatusOK},
		{"/signout", http.StatusOK},
		{"/scripts/script.js", http.StatusOK},
		{"/images/icons/house_with_garden.png", http.StatusOK},
		{"/static/css/global.css", http.StatusOK},
		{"/unknown-page", http.StatusNotFound},
	} {
		t.Run(tc.path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if rec.Code != tc.status {
				t.Fatalf("status = %d, want %d", rec.Code, tc.status)
			}
		})
	}
}

func TestPublicRouteRejectsPost(t *testing.T) {
	mux := http.NewServeMux()
	Register(mux)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/about", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want 405", rec.Code)
	}
}
