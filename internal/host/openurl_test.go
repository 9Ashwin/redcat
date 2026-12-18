package host

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestOpenExternalEndpoint(t *testing.T) {
	var opened []string
	old := openExternalURL
	openExternalURL = func(url string) error {
		opened = append(opened, url)
		return nil
	}
	t.Cleanup(func() { openExternalURL = old })

	h := testServer(t, Options{State: NewStateStore("")})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, localRequest(t, "POST", "/api/system/open", strings.NewReader(`{"url":"https://github.com/login/oauth/authorize?client_id=x"}`)))
	if rec.Code != 200 {
		t.Fatalf("open = %d %s", rec.Code, rec.Body.String())
	}
	if len(opened) != 1 || !strings.HasPrefix(opened[0], "https://github.com/login/oauth/authorize") {
		t.Fatalf("opened = %v", opened)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, localRequest(t, "POST", "/api/system/open", strings.NewReader(`{"url":"http://127.0.0.1:4321/oauth"}`)))
	if rec.Code != 200 {
		t.Fatalf("loopback open = %d %s", rec.Code, rec.Body.String())
	}
	if len(opened) != 2 || opened[1] != "http://127.0.0.1:4321/oauth" {
		t.Fatalf("opened = %v", opened)
	}

	for _, bad := range []string{"file:///etc/passwd", "javascript:alert(1)", "http://example.com/", "not a url"} {
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, localRequest(t, "POST", "/api/system/open", strings.NewReader(`{"url":"`+bad+`"}`)))
		if rec.Code != 400 {
			t.Errorf("bad url %q = %d %s", bad, rec.Code, rec.Body.String())
		}
	}
	if len(opened) != 2 {
		t.Fatalf("bad URLs reached the system opener: %v", opened)
	}
}
