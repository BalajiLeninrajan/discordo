// Package captcha solves the hCaptcha challenges Discord answers some login requests with, by showing the challenge in the browser.
package captcha

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	json "encoding/json/v2"
	"errors"
	"html/template"
	"io"
	"log/slog"
	"net"
	"net/http"
	"slices"
	"time"

	"github.com/ayn2op/arikawa/v3/utils/httputil"
	"github.com/ayn2op/tview"
	"github.com/ayn2op/tview/cmd"
	"github.com/skratchdot/open-golang/open"
)

// timeout is how long the page waits for the captcha to be solved.
const timeout = 5 * time.Minute

// Challenge is the captcha Discord asks for in a 400 response.
type Challenge struct {
	SiteKey   string `json:"captcha_sitekey"`
	Service   string `json:"captcha_service"`
	SessionID string `json:"captcha_session_id"`
	RqData    string `json:"captcha_rqdata"`
	RqToken   string `json:"captcha_rqtoken"`
}

// FromError returns the challenge in err if Discord refused the request until a captcha is solved.
func FromError(err error) (*Challenge, bool) {
	var httpErr *httputil.HTTPError
	if !errors.As(err, &httpErr) || httpErr.Status != http.StatusBadRequest {
		return nil, false
	}

	var body struct {
		Key []string `json:"captcha_key"`
		Challenge
	}
	if json.Unmarshal(httpErr.Body, &body) != nil || body.SiteKey == "" {
		return nil, false
	}
	if !slices.Contains(body.Key, "captcha-required") {
		return nil, false
	}
	if body.Service != "" && body.Service != "hcaptcha" {
		return nil, false
	}
	return &body.Challenge, true
}

// Headers returns the headers that answer c with the solved key.
func (c *Challenge) Headers(key string) http.Header {
	h := http.Header{}
	h.Set("X-Captcha-Key", key)
	if c.RqToken != "" {
		h.Set("X-Captcha-Rqtoken", c.RqToken)
	}
	if c.SessionID != "" {
		h.Set("X-Captcha-Session-Id", c.SessionID)
	}
	return h
}

// Server serves a page that shows the challenge and takes the solved key back.
type Server struct {
	url      string
	listener net.Listener
	server   *http.Server
	keys     chan string
}

// Serve starts a server on a random loopback port. The page is behind a random path, so other local pages cannot post a key.
func Serve(c *Challenge) (*Server, error) {
	// hCaptcha refuses "localhost" as a host but accepts 127.0.0.1.
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}

	secret := make([]byte, 16)
	rand.Read(secret)
	path := "/" + hex.EncodeToString(secret)

	s := &Server{
		url:      "http://" + listener.Addr().String() + path,
		listener: listener,
		keys:     make(chan string, 1),
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET "+path, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := page.Execute(w, c); err != nil {
			slog.Error("failed to write the captcha page", "err", err)
		}
	})
	mux.HandleFunc("POST "+path, func(w http.ResponseWriter, r *http.Request) {
		key, err := io.ReadAll(io.LimitReader(r.Body, 64<<10))
		if err != nil || len(key) == 0 {
			http.Error(w, "empty key", http.StatusBadRequest)
			return
		}
		select {
		case s.keys <- string(key):
		default:
		}
		w.WriteHeader(http.StatusNoContent)
	})
	s.server = &http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	go func() {
		if err := s.server.Serve(listener); !errors.Is(err, http.ErrServerClosed) {
			slog.Error("failed to serve the captcha page", "err", err)
		}
	}()
	return s, nil
}

// URL returns the address of the page.
func (s *Server) URL() string {
	return s.url
}

// Wait returns the solved key once the page posts it.
func (s *Server) Wait(ctx context.Context) (string, error) {
	select {
	case key := <-s.keys:
		return key, nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

// Close stops the server.
func (s *Server) Close() error {
	return s.server.Close()
}

// RequiredMsg asks for the captcha to be solved at URL, opened in the browser if it could be.
type RequiredMsg struct {
	URL    string
	server *Server
	retry  func(key string) tview.Msg
}

// Require serves the page for c and opens it in the browser. retry runs the refused request again with the solved key, and can return another RequiredMsg.
func Require(c *Challenge, retry func(key string) tview.Msg) tview.Msg {
	server, err := Serve(c)
	if err != nil {
		return err
	}
	// The URL is shown too, so a browser that fails to open is not fatal.
	_ = open.Start(server.URL())
	return RequiredMsg{URL: server.URL(), server: server, retry: retry}
}

// Wait waits for the key, then retries the refused request with it.
func (m RequiredMsg) Wait() tview.Cmd {
	return cmd.Task(func() tview.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()
		key, err := m.server.Wait(ctx)
		_ = m.server.Close()
		if errors.Is(err, context.DeadlineExceeded) {
			return errors.New("the captcha was not solved in time")
		}
		if err != nil {
			return err
		}
		return m.retry(key)
	})
}

var page = template.Must(template.New("captcha").Parse(`<!DOCTYPE html>
<html>
<head>
<meta charset="utf-8">
<title>discordo captcha</title>
<style>
body { font-family: sans-serif; display: flex; flex-direction: column; align-items: center; justify-content: center; min-height: 90vh; background: #1e1e2e; color: #cdd6f4; }
</style>
<script src="https://js.hcaptcha.com/1/api.js?onload=onLoad&render=explicit" async defer></script>
</head>
<body>
<p id="status">Solve the captcha to finish logging in to discordo.</p>
<div id="captcha"></div>
<script>
const siteKey = {{.SiteKey}};
const rqData = {{.RqData}};
function onLoad() {
	const id = hcaptcha.render("captcha", { sitekey: siteKey, theme: "dark", callback: onSolved });
	if (rqData) hcaptcha.setData(id, { rqdata: rqData });
}
function onSolved(key) {
	const status = document.getElementById("status");
	fetch(location.pathname, { method: "POST", body: key })
		.then(r => { status.textContent = r.ok ? "Done. You can close this tab and go back to discordo." : "discordo did not take the answer. Try again."; })
		.catch(() => { status.textContent = "Could not reach discordo. Is it still running?"; });
}
</script>
</body>
</html>
`))
