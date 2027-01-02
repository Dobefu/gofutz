package index

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestIndexTitleFromModule checks that the page title uses the last part of the
// module name. It changes the working directory, so it isn't parallel.
func TestIndexTitleFromModule(t *testing.T) {
	root := t.TempDir()

	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/widgets\n"), 0600); err != nil {
		t.Fatalf("expected no error, got: %s", err.Error())
	}

	t.Chdir(root)

	req := httptest.NewRequest(http.MethodGet, "/?sort=coverage-desc", nil)
	rec := httptest.NewRecorder()

	Handle(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	if !strings.Contains(rec.Body.String(), "widgets | GoFutz") {
		t.Fatalf("expected the module name in the title")
	}
}
