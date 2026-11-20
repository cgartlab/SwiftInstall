package gui

import (
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// The same shell must serve every host; only the injected boot block differs.
func TestIndexInjectsHostAndVersion(t *testing.T) {
	sub, err := fs.Sub(assetsFS, "assets")
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		host string
		want string
	}{
		{"", `window.__SIS_HOST__="web"`},
		{"web", `window.__SIS_HOST__="web"`},
		{"native", `window.__SIS_HOST__="native"`},
		{"cloud", `window.__SIS_HOST__="cloud"`},
	}
	for _, c := range cases {
		s := &server{opts: Options{Host: c.host, Version: "9.9.9"}}
		h := s.indexHandler(sub)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("host %q: status = %d", c.host, rec.Code)
		}
		body := rec.Body.String()
		if !strings.Contains(body, c.want) {
			t.Errorf("host %q: body missing %q", c.host, c.want)
		}
		if !strings.Contains(body, `window.__SIS_VERSION__="9.9.9"`) {
			t.Errorf("host %q: version not injected", c.host)
		}
		if strings.Contains(body, "<!--SIS_BOOT-->") {
			t.Errorf("host %q: boot placeholder left in output", c.host)
		}
		if !strings.Contains(body, `data-view="library"`) {
			t.Errorf("host %q: shell markup missing", c.host)
		}
	}
}
