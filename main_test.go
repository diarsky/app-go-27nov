package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPageRoutesRenderServerPages(t *testing.T) {
	handler, err := newHandler()
	if err != nil {
		t.Fatal(err)
	}

	for _, currentPage := range pages {
		t.Run(currentPage.Path, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, currentPage.Path, nil)
			response := httptest.NewRecorder()

			handler.ServeHTTP(response, request)

			if response.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
			}
			if !strings.Contains(response.Body.String(), "<h1>"+currentPage.Heading+"</h1>") {
				t.Fatalf("response does not contain page heading %q", currentPage.Heading)
			}
			if !strings.Contains(response.Body.String(), `aria-current="page"`) {
				t.Fatal("response does not mark the active navigation link")
			}
		})
	}
}

func TestHandlerServesAssetsAndRejectsUnknownRoutes(t *testing.T) {
	handler, err := newHandler()
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		path       string
		statusCode int
		contains   string
	}{
		{path: "/static/app.css", statusCode: http.StatusOK, contains: ".sidebar"},
		{path: "/unknown", statusCode: http.StatusNotFound},
	}
	for _, test := range tests {
		request := httptest.NewRequest(http.MethodGet, test.path, nil)
		response := httptest.NewRecorder()

		handler.ServeHTTP(response, request)

		if response.Code != test.statusCode {
			t.Errorf("%s: status = %d, want %d", test.path, response.Code, test.statusCode)
		}
		if test.contains != "" && !strings.Contains(response.Body.String(), test.contains) {
			t.Errorf("%s: response does not contain %q", test.path, test.contains)
		}
	}
}

func TestPageRoutesAllowOnlyGet(t *testing.T) {
	handler, err := newHandler()
	if err != nil {
		t.Fatal(err)
	}

	request := httptest.NewRequest(http.MethodPost, "/", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	if response.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusMethodNotAllowed)
	}
	if response.Header().Get("Allow") != http.MethodGet {
		t.Fatalf("Allow = %q, want %q", response.Header().Get("Allow"), http.MethodGet)
	}
}
