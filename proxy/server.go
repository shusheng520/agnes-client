package proxy

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"path"
	"strings"
	"sync"
	"time"

	"agnes-client/logger"
)

type Server struct {
	mu      sync.Mutex
	srv     *http.Server
	log     *logger.Logger
	running bool
	port    int
	baseURL string
	token   string

	// OnRequest 当代理转发请求完成时回调（用于监控等）
	OnRequest func(method, path string, statusCode int, durationMs int64)
}

func New(log *logger.Logger) *Server {
	return &Server{log: log}
}

func (s *Server) Update(baseURL, token string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.baseURL = strings.TrimRight(baseURL, "/")
	s.token = token
}

func (s *Server) Start(port int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.running {
		if s.port == port {
			return nil
		}
		s.stopLocked()
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/v1/", s.handleRequest)
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		if !isLoopback(r.RemoteAddr) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})

	s.srv = &http.Server{
		Addr:    fmt.Sprintf("127.0.0.1:%d", port),
		Handler: mux,
	}

	go func() {
		s.log.Info("代理服务器已启动，监听端口 %d", port)
		if err := s.srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			s.log.Error("代理服务器异常: %v", err)
		}
	}()

	s.running = true
	s.port = port
	s.log.Info("代理服务器就绪: http://localhost:%d/v1", port)
	return nil
}

func (s *Server) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stopLocked()
}

func (s *Server) stopLocked() {
	if s.srv != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		s.srv.Shutdown(ctx)
		s.log.Info("代理服务器已停止")
	}
	s.running = false
	s.srv = nil
}

func (s *Server) IsRunning() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.running
}

// isLoopback 判断请求是否来自本机。
func isLoopback(remoteAddr string) bool {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		host = remoteAddr
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func (s *Server) handleRequest(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	if !isLoopback(r.RemoteAddr) {
		http.Error(w, `{"error":"forbidden: local requests only"}`, http.StatusForbidden)
		return
	}

	s.mu.Lock()
	baseURL, token := s.baseURL, s.token
	s.mu.Unlock()

	if baseURL == "" || token == "" {
		http.Error(w, `{"error":"proxy not ready: no credentials"}`, http.StatusBadGateway)
		return
	}

	targetPath := path.Clean("/" + strings.TrimPrefix(r.URL.Path, "/v1"))
	targetURL := baseURL + targetPath
	if r.URL.RawQuery != "" {
		targetURL += "?" + r.URL.RawQuery
	}

	outReq, err := http.NewRequest(r.Method, targetURL, r.Body)
	if err != nil {
		s.log.Error("代理创建请求失败: %v", err)
		http.Error(w, `{"error":"internal error"}`, http.StatusInternalServerError)
		if s.OnRequest != nil {
			s.OnRequest(r.Method, targetPath, http.StatusInternalServerError, time.Since(start).Milliseconds())
		}
		return
	}

	outReq.Header = r.Header.Clone()
	outReq.Header.Set("Authorization", "Bearer "+token)
	outReq.Header.Del("Host")
	outReq.Header.Del("Cookie")

	resp, err := http.DefaultTransport.RoundTrip(outReq)
	if err != nil {
		s.log.Error("代理转发失败 [%s]: %v", targetURL, err)
		http.Error(w, `{"error":"upstream error"}`, http.StatusBadGateway)
		if s.OnRequest != nil {
			s.OnRequest(r.Method, targetPath, http.StatusBadGateway, time.Since(start).Milliseconds())
		}
		return
	}
	defer resp.Body.Close()

	for k, v := range resp.Header {
		w.Header()[k] = v
	}
	w.WriteHeader(resp.StatusCode)
	io.Copy(w, resp.Body)

	if s.OnRequest != nil {
		s.OnRequest(r.Method, targetPath, resp.StatusCode, time.Since(start).Milliseconds())
	}
}
