package captcha

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/ayn2op/arikawa/v3/utils/httputil"
)

const body = `{"captcha_key":["captcha-required"],"captcha_sitekey":"site","captcha_service":"hcaptcha","captcha_session_id":"session","captcha_rqdata":"rqdata","captcha_rqtoken":"rqtoken"}`

func TestFromError(t *testing.T) {
	err := &httputil.HTTPError{Status: http.StatusBadRequest, Body: []byte(body)}
	c, ok := FromError(err)
	if !ok {
		t.Fatal("FromError did not find the challenge")
	}
	want := Challenge{SiteKey: "site", Service: "hcaptcha", SessionID: "session", RqData: "rqdata", RqToken: "rqtoken"}
	if *c != want {
		t.Fatalf("challenge = %+v, want %+v", *c, want)
	}

	h := c.Headers("key")
	for name, value := range map[string]string{"X-Captcha-Key": "key", "X-Captcha-Rqtoken": "rqtoken", "X-Captcha-Session-Id": "session"} {
		if got := h.Get(name); got != value {
			t.Errorf("%s = %q, want %q", name, got, value)
		}
	}
}

func TestFromErrorIgnoresOtherErrors(t *testing.T) {
	for name, err := range map[string]error{
		"nil":          nil,
		"plain":        errors.New("boom"),
		"unauthorized": &httputil.HTTPError{Status: http.StatusUnauthorized, Body: []byte(body)},
		"other 400":    &httputil.HTTPError{Status: http.StatusBadRequest, Body: []byte(`{"code":50035}`)},
		"other service": &httputil.HTTPError{Status: http.StatusBadRequest, Body: []byte(
			`{"captcha_key":["captcha-required"],"captcha_sitekey":"site","captcha_service":"recaptcha"}`)},
	} {
		if _, ok := FromError(err); ok {
			t.Errorf("%s: FromError found a challenge", name)
		}
	}
}

func TestServer(t *testing.T) {
	s, err := Serve(&Challenge{SiteKey: "site", RqData: `"</script>`})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close() //nolint:errcheck

	resp, err := http.Get(s.URL())
	if err != nil {
		t.Fatal(err)
	}
	page, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if !strings.Contains(string(page), `"site"`) {
		t.Error("page does not hold the site key")
	}
	if strings.Contains(string(page), `"</script>`) {
		t.Error("page does not escape rqdata")
	}

	// A wrong path must not reach the key.
	wrong := s.URL()[:strings.LastIndex(s.URL(), "/")] + "/nope"
	if resp, err := http.Post(wrong, "text/plain", strings.NewReader("bad")); err == nil {
		_ = resp.Body.Close()
	}

	resp, err = http.Post(s.URL(), "text/plain", strings.NewReader("key"))
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	key, err := s.Wait(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if key != "key" {
		t.Fatalf("key = %q, want %q", key, "key")
	}
}
