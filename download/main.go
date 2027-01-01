// A read-only, single-process server for the client packages in one release.
package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"flag"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	bytesPerSecond = 5_000_000
	maxDownloads   = 10
	perIP          = 2
	chunkSize      = 32 * 1024
)

var version = "dev"

//go:embed index.html
var page string

type item struct {
	Name, Title, Info, Size, SHA string
	file                         *os.File
	n                            int64
	data                         []byte
}

var clients = []item{
	{Name: "Reliquia-PC-3D-Beta-Windows-x64.zip", Title: "Windows 3D", Info: "x64 · 解压后打开 Play.exe 单机，或用 Online.cmd 联机"},
	{Name: "Reliquia-Android-Beta.apk", Title: "Android 安卓版", Info: "ARM64 / x86_64 · 横屏触控，自动适应屏幕安全区域"},
	{Name: "yggdrasil-esp32-xiaomiao.zip", Title: "ESP32 小喵机", Info: "经典 ESP32 · 烧录前请备份并核对分区"},
	{Name: "yggdrasil-cui-windows-amd64.zip", Title: "Windows 终端版", Info: "x64 · 在 UTF-8 终端运行 play.cmd"},
	{Name: "yggdrasil-cui-linux-amd64.zip", Title: "Linux 终端版", Info: "amd64 · 在 UTF-8 终端运行 ./play.sh"},
}

type service struct {
	routes map[string]*item
	mu     sync.Mutex
	active int
	byIP   map[netip.Addr]int
	next   time.Time
}

func (s *service) acquire(ip netip.Addr) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.active >= maxDownloads || s.byIP[ip] >= perIP {
		return false
	}
	s.active++
	s.byIP[ip]++
	return true
}

func (s *service) release(ip netip.Addr) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.active--
	s.byIP[ip]--
	if s.byIP[ip] == 0 {
		delete(s.byIP, ip)
	}
}

// Each chunk reserves time on the same clock, including partial GETs.
// Idle time never accumulates credit. No lock is held during a network write.
func (s *service) reserve(now time.Time, n int) time.Time {
	s.mu.Lock()
	defer s.mu.Unlock()
	if now.After(s.next) {
		s.next = now
	}
	s.next = s.next.Add(time.Duration(n) * time.Second / bytesPerSecond)
	return s.next
}

type paced struct {
	http.ResponseWriter
	ctx     context.Context
	service *service
}

func (p paced) Write(data []byte) (int, error) {
	done := 0
	for len(data) > 0 {
		n := min(len(data), chunkSize)
		timer := time.NewTimer(time.Until(p.service.reserve(time.Now(), n)))
		select {
		case <-p.ctx.Done():
			timer.Stop()
			return done, p.ctx.Err()
		case <-timer.C:
		}
		// Timeout stalled clients without cutting off long, healthy downloads.
		_ = http.NewResponseController(p.ResponseWriter).SetWriteDeadline(time.Now().Add(30 * time.Second))
		written, err := p.ResponseWriter.Write(data[:n])
		done += written
		if err != nil {
			return done, err
		}
		if written != n {
			return done, io.ErrShortWrite
		}
		data = data[n:]
	}
	return done, nil
}

func (s *service) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; frame-ancestors 'none'")
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "GET or HEAD only", http.StatusMethodNotAllowed)
		return
	}
	entry := s.routes[r.URL.Path]
	if entry == nil {
		http.NotFound(w, r)
		return
	}
	if strings.Contains(r.Header.Get("Range"), ",") || len(r.Header.Values("Range")) > 1 {
		w.Header().Set("Content-Range", fmt.Sprintf("bytes */%d", entry.n))
		http.Error(w, "one range per request", http.StatusRequestedRangeNotSatisfiable)
		return
	}
	if r.Method == http.MethodGet {
		peer, err := netip.ParseAddrPort(r.RemoteAddr)
		if err != nil {
			http.Error(w, "invalid peer", 400)
			return
		}
		ip := peer.Addr().Unmap()
		if !s.acquire(ip) {
			w.Header().Set("Retry-After", "3")
			http.Error(w, "下载繁忙，请稍后重试", http.StatusTooManyRequests)
			return
		}
		defer s.release(ip)
		w = paced{w, r.Context(), s}
	}
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("ETag", fmt.Sprintf("%q", entry.SHA))
	var content io.ReadSeeker
	if entry.file != nil {
		content = io.NewSectionReader(entry.file, 0, entry.n)
		if strings.HasSuffix(entry.Name, ".apk") {
			w.Header().Set("Content-Type", "application/vnd.android.package-archive")
		} else {
			w.Header().Set("Content-Type", "application/zip")
		}
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", entry.Name))
	} else {
		content = bytes.NewReader(entry.data)
		if entry.Name == "SHA256SUMS" {
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		} else {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
		}
	}
	http.ServeContent(w, r, entry.Name, time.Time{}, content)
}

func (s *service) close() {
	for _, e := range s.routes {
		if e.file != nil {
			e.file.Close()
		}
	}
}

func (s *service) addText(path, name string, data []byte) {
	s.routes[path] = &item{Name: name, data: data, n: int64(len(data)), SHA: fmt.Sprintf("%x", sha256.Sum256(data))}
}

func openService(dir string) (*service, error) {
	s := &service{routes: make(map[string]*item), byIP: make(map[netip.Addr]int)}
	success := false
	defer func() {
		if !success {
			s.close()
		}
	}()
	sums, err := os.ReadFile(filepath.Join(dir, "SHA256SUMS"))
	if err != nil {
		return nil, err
	}
	expected := make(map[string]string)
	for _, line := range strings.Split(string(sums), "\n") {
		if line == "" {
			continue
		}
		digest, name, ok := strings.Cut(strings.TrimSuffix(line, "\r"), "  ")
		if !ok || len(digest) != 64 || expected[name] != "" {
			return nil, fmt.Errorf("invalid SHA256SUMS")
		}
		expected[name] = digest
	}
	var rows []*item
	var verified bytes.Buffer
	for _, spec := range clients {
		path := filepath.Join(dir, spec.Name)
		info, err := os.Lstat(path)
		if err != nil {
			return nil, err
		}
		if !info.Mode().IsRegular() || info.Size() == 0 {
			return nil, fmt.Errorf("not a regular client: %s", spec.Name)
		}
		spec.file, err = os.Open(path)
		if err != nil {
			return nil, err
		}
		s.routes["/"+spec.Name] = &spec
		h := sha256.New()
		spec.n, err = io.Copy(h, spec.file)
		if err != nil {
			return nil, err
		}
		spec.SHA = hex.EncodeToString(h.Sum(nil))
		if spec.SHA != expected[spec.Name] {
			return nil, fmt.Errorf("checksum mismatch: %s", spec.Name)
		}
		spec.Size = fmt.Sprintf("%.1f MB", float64(spec.n)/1e6)
		rows = append(rows, &spec)
		fmt.Fprintf(&verified, "%s  %s\n", spec.SHA, spec.Name)
	}
	s.addText("/SHA256SUMS", "SHA256SUMS", verified.Bytes())
	var index bytes.Buffer
	tpl, err := template.New("download").Parse(page)
	if err != nil {
		return nil, err
	}
	if err = tpl.Execute(&index, struct {
		Version string
		Files   []*item
	}{version, rows}); err != nil {
		return nil, err
	}
	s.addText("/", "index.html", index.Bytes())
	success = true
	return s, nil
}

func main() {
	addr := flag.String("listen", ":54322", "HTTP listen address")
	dir := flag.String("dir", "/files", "directory containing release clients and SHA256SUMS")
	flag.Parse()
	svc, err := openService(*dir)
	if err != nil {
		log.Fatal(err)
	}
	defer svc.close()
	server := http.Server{Addr: *addr, Handler: svc, ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second, MaxHeaderBytes: 16 << 10}
	log.Printf("Yggdrasil %s on %s, %d B/s, %d downloads, %d per IP", version, *addr, bytesPerSecond, maxDownloads, perIP)
	log.Fatal(server.ListenAndServe())
}
