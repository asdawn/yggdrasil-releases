package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func fixture(t *testing.T) (*service, string) {
	t.Helper()
	root := t.TempDir()
	var list strings.Builder
	for i, c := range clients {
		data := []byte(fmt.Sprintf("archive%d", i))
		if err := os.WriteFile(filepath.Join(root, c.Name), data, 0600); err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(&list, "%x  %s\n", sha256.Sum256(data), c.Name)
	}
	if err := os.WriteFile(filepath.Join(root, "SHA256SUMS"), []byte(list.String()), 0600); err != nil {
		t.Fatal(err)
	}
	svc, err := openService(root)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(svc.close)
	return svc, root
}

func request(s *service, method, path, addr, rng string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, nil)
	r.RemoteAddr = addr
	r.Header.Set("X-Forwarded-For", "203.0.113.97")
	if rng != "" {
		r.Header.Set("Range", rng)
	}
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	return w
}

func TestRoutes(t *testing.T) {
	s, root := fixture(t)
	path := "/" + clients[0].Name
	for _, tc := range []struct {
		method, path, rng string
		status            int
		body              string
	}{
		{"GET", "/", "", 200, "Windows 3D"},
		{"GET", "/SHA256SUMS", "", 200, clients[3].Name},
		{"HEAD", path, "", 200, ""},
		{"GET", path, "bytes=1-3", 206, "rch"},
		{"GET", path, "bytes=0-1,3-4", 416, ""},
		{"GET", path, "bytes=200-", 416, ""},
		{"GET", "/..%2Fetc%2Fpasswd", "", 404, ""},
		{"GET", "/yggdrasil-server-linux-amd64.docker.tar.gz", "", 404, ""},
		{"POST", path, "", 405, ""},
	} {
		w := request(s, tc.method, tc.path, "127.0.0.1:1", tc.rng)
		if w.Code != tc.status || !strings.Contains(w.Body.String(), tc.body) {
			t.Errorf("%v HTTP %d %q", tc, w.Code, w.Body.String())
		}
		if tc.method == "HEAD" && (w.Body.Len() != 0 || w.Header().Get("Content-Length") != "8") {
			t.Fatal("HEAD response")
		}
	}
	if err := os.WriteFile(filepath.Join(root, "SHA256SUMS"), []byte(""), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := openService(root); err == nil {
		t.Fatal("accepted missing checksum")
	}
}

type blocked struct {
	*httptest.ResponseRecorder
	ready, stop chan struct{}
}

func (w blocked) Write(p []byte) (int, error) {
	close(w.ready)
	<-w.stop
	return w.ResponseRecorder.Write(p)
}
func TestParallel(t *testing.T) {
	s, _ := fixture(t)
	path := "/" + clients[1].Name
	var done []chan bool
	stop := make(chan struct{})
	for i := 0; i < 10; i++ {
		started := make(chan struct{})
		finished := make(chan bool, 1)
		addr := fmt.Sprintf("192.0.2.%d:%d", i/2+1, 1234+i)
		go func() {
			w := blocked{httptest.NewRecorder(), started, stop}
			r := httptest.NewRequest("GET", path, nil)
			r.RemoteAddr = addr
			r.Header.Set("X-Forwarded-For", "203.0.113.97")
			s.ServeHTTP(w, r)
			finished <- w.Code == 200
		}()
		done = append(done, finished)
		select {
		case <-started:
		case <-time.After(2 * time.Second):
			t.Fatal("request didn't start")
		}
		if i == 1 {
			r := request(s, "GET", path, "[::ffff:192.0.2.1]:7777", "bytes=1-")
			if r.Code != 429 || r.Header().Get("Retry-After") == "" {
				t.Error("per-IP quota")
			}
		}
	}
	if request(s, "GET", path, "192.0.2.8:8000", "").Code != 429 {
		t.Error("total quota")
	}
	close(stop)
	for _, d := range done {
		if !<-d {
			t.Fatal("unexpected denied transfer")
		}
	}
	if s.active != 0 || len(s.byIP) != 0 {
		t.Fatal("slot leak")
	}
	if request(s, "GET", path, "192.0.2.1:7777", "").Code != 200 {
		t.Fatal("retry")
	}
}
func TestClockAndAbort(t *testing.T) {
	s, _ := fixture(t)
	now := time.Now()
	for i := 0; i < 100; i++ {
		s.reserve(now, 25000)
	}
	if s.next.Sub(now) != 500*time.Millisecond {
		t.Fatal("global clock")
	}
	if s.reserve(now.Add(time.Minute), 5000).Sub(now) != time.Minute+time.Millisecond {
		t.Fatal("idle credit")
	}
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()
	p := paced{w, t.Context(), s}
	ctx, cancel := context.WithCancel(r.Context())
	p.ctx = ctx
	cancel()
	if _, err := p.Write(bytes.Repeat([]byte("x"), 512)); err == nil || w.Body.Len() > 0 {
		t.Fatal("client cancellation")
	}
}

func TestAndroidAPK(t *testing.T) {
	svc, _ := fixture(t)
	const path = "/Reliquia-Android-Beta.apk"
	for _, method := range []string{"HEAD", "GET"} {
		result := request(svc, method, path, "192.0.2.1:1234", "bytes=0-2")
		if result.Code != 206 || result.Header().Get("Content-Type") != "application/vnd.android.package-archive" ||
			!strings.Contains(result.Header().Get("Content-Disposition"), path[1:]) || (method == "GET" && result.Body.String() != "arc") {
			t.Fatalf("%s APK: %d %v", method, result.Code, result.Header())
		}
	}
}
