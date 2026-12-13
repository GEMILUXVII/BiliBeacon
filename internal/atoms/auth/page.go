package auth

import (
	"crypto/rand"
	_ "embed"
	"fmt"
	"log"
	"net"
	"net/http"
	"strings"
	"sync/atomic"
	"time"

	"rsc.io/qr"
)

//go:embed login.html
var pageHTML string

// A temporary, loopback-only viewer of the same QR displayed in the terminal.
// It cannot submit credentials or start a second login.
type loginPage struct {
	server *http.Server
	status atomic.Value
}

func showLoginPage(content string) *loginPage {
	code, err := qr.Encode(content, qr.M)
	if err != nil {
		return nil
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		log.Println("本地登录页不可用，请扫描终端二维码")
		return nil
	}
	host := listener.Addr().String()
	path := "/" + rand.Text() + "/"
	p := &loginPage{server: &http.Server{ReadTimeout: 5 * time.Second, WriteTimeout: 5 * time.Second}}
	p.setStatus("waiting")
	p.server.Handler = p.handler(host, path, code.PNG())
	go func() {
		if err := p.server.Serve(listener); err != nil && err != http.ErrServerClosed {
			log.Println("本地登录页已关闭，请扫描终端二维码")
		}
	}()
	fmt.Printf("也可在本机浏览器打开 http://%s%s\n请勿分享此临时链接或二维码。\n", host, path)
	return p
}

func (p *loginPage) handler(host, path string, png []byte) http.Handler {
	nonce := rand.Text()
	html := strings.ReplaceAll(pageHTML, "{{nonce}}", nonce)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; img-src 'self'; style-src 'unsafe-inline'; script-src 'nonce-"+nonce+"'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'")
		if r.Host != host || r.Method != http.MethodGet {
			http.NotFound(w, r)
			return
		}
		switch r.URL.Path {
		case path:
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(html))
		case path + "qr.png":
			if p.status.Load() != "waiting" {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write(png)
		case path + "status":
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			_, _ = fmt.Fprint(w, p.status.Load())
		default:
			http.NotFound(w, r)
		}
	})
}

func (p *loginPage) setStatus(status string) {
	if p != nil {
		p.status.Store(status)
	}
}

func (p *loginPage) close() {
	if p == nil {
		return
	}
	if p.status.Load() != "saved" {
		p.setStatus("failed")
	}
	// Give the browser a chance to observe completion without delaying startup.
	time.AfterFunc(5*time.Second, func() { _ = p.server.Close() })
}
