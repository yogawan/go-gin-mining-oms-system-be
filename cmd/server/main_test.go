package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestServerRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := newRouter()

	tests := []struct {
		name               string
		method             string
		path               string
		wantStatus         int
		wantContentType    string
		wantBodySubstrings []string
	}{
		{
			name:               "root service info",
			method:             http.MethodGet,
			path:               "/",
			wantStatus:         http.StatusOK,
			wantContentType:    "application/json",
			wantBodySubstrings: []string{`"service":"go-gin-mining-oms-system-be"`, `"name":"Mining OMS API"`, `"docs":"/docs"`},
		},
		{
			name:               "health endpoint",
			method:             http.MethodGet,
			path:               "/health",
			wantStatus:         http.StatusOK,
			wantContentType:    "application/json",
			wantBodySubstrings: []string{`"status":"ok"`, `"service":"go-gin-mining-oms-system-be"`, `"name":"Mining OMS API"`, `"timestamp":"`, `"uptime":"`},
		},
		{
			name:               "scalar docs page",
			method:             http.MethodGet,
			path:               "/docs",
			wantStatus:         http.StatusOK,
			wantContentType:    "text/html",
			wantBodySubstrings: []string{"@scalar/api-reference", "createApiReference('#app'", "url: '/openapi.yaml'"},
		},
		{
			name:               "openapi yaml spec",
			method:             http.MethodGet,
			path:               "/openapi.yaml",
			wantStatus:         http.StatusOK,
			wantContentType:    "application/yaml",
			wantBodySubstrings: []string{"openapi: 3.1.0", "/:", "/health:", "ServiceInfoResponse", "HealthResponse", "bearerAuth"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, nil)
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			if rec.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tc.wantStatus)
			}

			ct := rec.Header().Get("Content-Type")
			if !strings.Contains(ct, tc.wantContentType) {
				t.Fatalf("Content-Type = %q, want substring %q", ct, tc.wantContentType)
			}

			body := rec.Body.String()
			for _, sub := range tc.wantBodySubstrings {
				if !strings.Contains(body, sub) {
					t.Errorf("response body missing %q; got %q", sub, body)
				}
			}
		})
	}
}
