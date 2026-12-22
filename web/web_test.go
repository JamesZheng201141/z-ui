package web

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestServeIcon(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tests := []struct {
		name        string
		asset       string
		contentType string
	}{
		{name: "favicon", asset: "z-ui-favicon.ico", contentType: "image/vnd.microsoft.icon"},
		{name: "png", asset: "z-ui-favicon-32x32.png", contentType: "image/png"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			context, _ := gin.CreateTestContext(recorder)
			context.Request = httptest.NewRequest(http.MethodGet, "/", nil)

			serveIcon(context, test.asset, test.contentType)

			if recorder.Code != http.StatusOK {
				t.Fatalf("expected status 200, got %d", recorder.Code)
			}
			if got := recorder.Header().Get("Content-Type"); got != test.contentType {
				t.Fatalf("expected content type %q, got %q", test.contentType, got)
			}
			if got := recorder.Header().Get("Cache-Control"); got != "no-cache, no-store, must-revalidate" {
				t.Fatalf("unexpected cache control header: %q", got)
			}
			expected, err := assetsFS.ReadFile("assets/" + test.asset)
			if err != nil {
				t.Fatal(err)
			}
			if recorder.Body.Len() != len(expected) {
				t.Fatalf("expected %d bytes, got %d", len(expected), recorder.Body.Len())
			}
		})
	}
}
