package proxy

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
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
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})

	// Bind synchronously so that a failure (e.g. port already in use) is
	// reported to the caller instead of being lost inside the serve goroutine.
	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return fmt.Errorf("监听端口 %d 失败: %w", port, err)
	}

	srv := &http.Server{Handler: mux}
	s.srv = srv

	go func() {
		s.log.Info("代理服务器已启动，监听端口 %d", port)
		if err := srv.Serve(listener); err != nil && err != http.ErrServerClosed {
			s.log.Error("代理服务器异常: %v", err)
			s.mu.Lock()
			if s.srv == srv {
				s.running = false
				s.srv = nil
			}
			s.mu.Unlock()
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
		if err := s.srv.Shutdown(ctx); err != nil {
			s.log.Error("代理服务器关闭异常: %v", err)
		} else {
			s.log.Info("代理服务器已停止")
		}
	}
	s.running = false
	s.srv = nil
}

func (s *Server) IsRunning() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.running
}

func (s *Server) handleRequest(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	s.mu.Lock()
	baseURL, token := s.baseURL, s.token
	s.mu.Unlock()

	if baseURL == "" || token == "" {
		http.Error(w, `{"error":"proxy not ready: no credentials"}`, http.StatusBadGateway)
		return
	}

	targetPath := strings.TrimPrefix(r.URL.Path, "/v1")
	if !strings.HasPrefix(targetPath, "/") {
		targetPath = "/" + targetPath
	}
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

	resp, err := http.DefaultTransport.RoundTrip(outReq)
	if err != nil {
		s.log.Error("代理转发失败 [%s]: %v", targetURL, err)
		http.Error(w, fmt.Sprintf(`{"error":"upstream error: %s"}`, err.Error()), http.StatusBadGateway)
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
	if _, err := io.Copy(w, resp.Body); err != nil {
		s.log.Error("代理响应写回失败 [%s]: %v", targetURL, err)
	}

	if s.OnRequest != nil {
		s.OnRequest(r.Method, targetPath, resp.StatusCode, time.Since(start).Milliseconds())
	}
}
