package main

import (
	"encoding/json"
	"go-code/config"
	"go-code/utils"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestRoutes_HealthCheckAndService1(t *testing.T) {
	gin.SetMode(gin.TestMode)
	t.Setenv(config.EnvVar, "")

	app, err := InitializeApp()
	if err != nil {
		t.Fatalf("InitializeApp failed: %v", err)
	}

	for _, path := range []string{"/api/v1/healthCheck/status", "/api/service1"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		w := httptest.NewRecorder()
		app.router.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("%s returned %d, want 200 (body: %s)", path, w.Code, w.Body.String())
		}

		var resp utils.ApiResp
		if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
			t.Fatalf("%s invalid JSON: %v", path, err)
		}
		if resp.Status != "OK" {
			t.Fatalf("%s status = %q, want OK", path, resp.Status)
		}
	}
}
