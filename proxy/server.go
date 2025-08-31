package proxy

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/llm-proxy/config"
	"github.com/llm-proxy/streaming"
)

// Server represents the proxy server
type Server struct {
	config     *config.Config
	httpClient *http.Client
	streamer   *streaming.Streamer
}

// New creates a new proxy server instance
func New(cfg *config.Config) *Server {
	// Create HTTP client with TLS configuration
	client := &http.Client{
		Timeout: 300 * time.Second, // 5 minutes timeout for LLM responses
	}
	
	if cfg.Environment.SkipTLSVerify {
		client.Transport = &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		}
	}

	return &Server{
		config:     cfg,
		httpClient: client,
		streamer:   streaming.New(),
	}
}

// Start starts the proxy server on the specified port
func (s *Server) Start(port string) error {
	http.HandleFunc("/", s.handleRequest)
	http.HandleFunc("/health", s.handleHealth)
	
	addr := ":" + port
	log.Printf("Proxy server listening on %s", addr)
	return http.ListenAndServe(addr, nil)
}

// handleHealth provides a health check endpoint
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"status":      "healthy",
		"environment": s.config.Environment.Name,
	})
}

// handleRequest handles incoming requests and proxies them to downstream
func (s *Server) handleRequest(w http.ResponseWriter, r *http.Request) {
	// Find matching model configuration
	model, found := s.config.GetModelByAgentPath(r.URL.Path)
	if !found {
		s.writeErrorResponse(w, http.StatusNotFound, "Model not found for path: "+r.URL.Path)
		return
	}

	log.Printf("Processing request for model: %s, provider: %s", model.Name, model.Provider)

	// Read request body
	body, err := io.ReadAll(r.Body)
	if err != nil {
		s.writeErrorResponse(w, http.StatusBadRequest, "Failed to read request body")
		return
	}
	defer r.Body.Close()

	// Check if client expects streaming response
	isStreamingRequest := s.isStreamingRequest(r, body)

	// Create downstream request
	downstreamURL := s.config.Environment.BaseURL + model.DownstreamPath
	downstreamReq, err := http.NewRequest(r.Method, downstreamURL, bytes.NewReader(body))
	if err != nil {
		s.writeErrorResponse(w, http.StatusInternalServerError, "Failed to create downstream request")
		return
	}

	// Copy headers from original request
	s.copyHeaders(r, downstreamReq)

	// Add authentication header
	downstreamReq.Header.Set("Authorization", "Bearer "+s.config.Environment.BearerToken)

	// Make downstream request
	resp, err := s.httpClient.Do(downstreamReq)
	if err != nil {
		log.Printf("Downstream request failed: %v", err)
		s.writeErrorResponse(w, http.StatusBadGateway, "Downstream request failed")
		return
	}
	defer resp.Body.Close()

	// Read downstream response
	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		s.writeErrorResponse(w, http.StatusBadGateway, "Failed to read downstream response")
		return
	}

	// Copy response headers
	for key, values := range resp.Header {
		for _, value := range values {
			w.Header().Add(key, value)
		}
	}

	// Handle streaming vs non-streaming response
	if isStreamingRequest && resp.StatusCode == http.StatusOK {
		s.handleStreamingResponse(w, responseBody, model)
	} else {
		// Pass through non-streaming response as-is
		w.WriteHeader(resp.StatusCode)
		w.Write(responseBody)
	}

	log.Printf("Request completed for model: %s, status: %d", model.Name, resp.StatusCode)
}

// isStreamingRequest checks if the client expects a streaming response
func (s *Server) isStreamingRequest(r *http.Request, body []byte) bool {
	// Check Accept header
	if strings.Contains(r.Header.Get("Accept"), "text/event-stream") {
		return true
	}

	// Check if request body contains stream: true
	var requestData map[string]interface{}
	if err := json.Unmarshal(body, &requestData); err == nil {
		if stream, exists := requestData["stream"]; exists {
			if streamBool, ok := stream.(bool); ok && streamBool {
				return true
			}
		}
	}

	return false
}

// handleStreamingResponse simulates streaming response from non-streaming downstream
func (s *Server) handleStreamingResponse(w http.ResponseWriter, responseBody []byte, model *config.Model) {
	// Set streaming headers
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Transfer-Encoding", "chunked")

	// Start streaming
	flusher, ok := w.(http.Flusher)
	if !ok {
		log.Printf("Warning: ResponseWriter does not support flushing")
	}

	// Parse the response and stream it
	s.streamer.StreamResponse(w, flusher, responseBody, model.Provider)
}

// copyHeaders copies headers from source to destination request
func (s *Server) copyHeaders(src *http.Request, dst *http.Request) {
	// Copy all headers except those we'll handle specifically
	skipHeaders := map[string]bool{
		"Authorization": true,
		"Host":          true,
		"Content-Length": true,
	}

	for key, values := range src.Header {
		if !skipHeaders[key] {
			for _, value := range values {
				dst.Header.Add(key, value)
			}
		}
	}

	// Set content type if not already set
	if dst.Header.Get("Content-Type") == "" {
		dst.Header.Set("Content-Type", "application/json")
	}
}

// writeErrorResponse writes an error response in JSON format
func (s *Server) writeErrorResponse(w http.ResponseWriter, statusCode int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	
	errorResp := map[string]interface{}{
		"error": map[string]interface{}{
			"message": message,
			"type":    "proxy_error",
			"code":    statusCode,
		},
	}
	
	json.NewEncoder(w).Encode(errorResp)
	log.Printf("Error response: %d - %s", statusCode, message)
}