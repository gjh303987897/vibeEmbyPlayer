package streamproxy

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
)

type ProxyConfig struct {
	Enabled bool
	URL     string
}

type Stream struct {
	ID        string
	TargetURL string
	Headers   http.Header
	Proxy     ProxyConfig
	OnBytes   func(int64)
}

type Service struct {
	mu      sync.Mutex
	server  *http.Server
	baseURL string
	streams map[string]Stream
}

func NewService() *Service {
	return &Service{streams: map[string]Stream{}}
}

func (s *Service) Register(ctx context.Context, stream Stream) (string, error) {
	if strings.TrimSpace(stream.TargetURL) == "" {
		return "", fmt.Errorf("target stream url is required")
	}
	if stream.ID == "" {
		return "", fmt.Errorf("stream id is required")
	}
	if err := s.ensureServer(); err != nil {
		return "", err
	}
	s.mu.Lock()
	s.streams[stream.ID] = stream
	s.mu.Unlock()
	return s.baseURL + "/stream/" + url.PathEscape(stream.ID), nil
}

func (s *Service) Unregister(id string) {
	s.mu.Lock()
	delete(s.streams, id)
	s.mu.Unlock()
}

func (s *Service) ensureServer() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.server != nil {
		return nil
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return fmt.Errorf("start local stream proxy: %w", err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/stream/", s.handleStream)
	s.server = &http.Server{Handler: mux}
	s.baseURL = "http://" + listener.Addr().String()
	go func() {
		_ = s.server.Serve(listener)
	}()
	return nil
}

func (s *Service) handleStream(writer http.ResponseWriter, request *http.Request) {
	id := strings.TrimPrefix(request.URL.Path, "/stream/")
	id, _ = url.PathUnescape(id)
	s.mu.Lock()
	stream, ok := s.streams[id]
	s.mu.Unlock()
	if !ok {
		http.NotFound(writer, request)
		return
	}

	targetRequest, err := http.NewRequestWithContext(request.Context(), http.MethodGet, stream.TargetURL, nil)
	if err != nil {
		http.Error(writer, err.Error(), http.StatusBadRequest)
		return
	}
	for key, values := range stream.Headers {
		for _, value := range values {
			targetRequest.Header.Add(key, value)
		}
	}
	if rangeHeader := request.Header.Get("Range"); rangeHeader != "" {
		targetRequest.Header.Set("Range", rangeHeader)
	}

	response, err := s.httpClient(stream.Proxy).Do(targetRequest)
	if err != nil {
		http.Error(writer, err.Error(), http.StatusBadGateway)
		return
	}
	defer response.Body.Close()

	for key, values := range response.Header {
		for _, value := range values {
			writer.Header().Add(key, value)
		}
	}
	writer.WriteHeader(response.StatusCode)
	counter := &countingWriter{writer: writer, onBytes: stream.OnBytes}
	_, _ = io.Copy(counter, response.Body)
}

func (s *Service) httpClient(proxy ProxyConfig) *http.Client {
	if !proxy.Enabled || strings.TrimSpace(proxy.URL) == "" {
		return http.DefaultClient
	}
	parsed, err := url.Parse(proxy.URL)
	if err != nil {
		return http.DefaultClient
	}
	return &http.Client{
		Transport: &http.Transport{Proxy: http.ProxyURL(parsed)},
	}
}

type countingWriter struct {
	writer  http.ResponseWriter
	onBytes func(int64)
}

func (w *countingWriter) Write(data []byte) (int, error) {
	n, err := w.writer.Write(data)
	if n > 0 && w.onBytes != nil {
		w.onBytes(int64(n))
	}
	return n, err
}
