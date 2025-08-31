package streaming

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Streamer handles the simulation of streaming responses
type Streamer struct {
	chunkDelay time.Duration
}

// New creates a new streamer instance
func New() *Streamer {
	return &Streamer{
		chunkDelay: 50 * time.Millisecond, // Delay between chunks to simulate streaming
	}
}

// StreamResponse converts a non-streaming response into a streaming response
func (s *Streamer) StreamResponse(w http.ResponseWriter, flusher http.Flusher, responseBody []byte, provider string) {
	switch provider {
	case "openai":
		s.streamOpenAIResponse(w, flusher, responseBody)
	case "google":
		s.streamGoogleResponse(w, flusher, responseBody)
	case "anthropic":
		s.streamAnthropicResponse(w, flusher, responseBody)
	default:
		s.streamGenericResponse(w, flusher, responseBody)
	}
}

// streamOpenAIResponse streams OpenAI-compatible response
func (s *Streamer) streamOpenAIResponse(w http.ResponseWriter, flusher http.Flusher, responseBody []byte) {
	var response map[string]interface{}
	if err := json.Unmarshal(responseBody, &response); err != nil {
		log.Printf("Failed to parse OpenAI response: %v", err)
		s.streamGenericResponse(w, flusher, responseBody)
		return
	}

	// Extract content from OpenAI response
	choices, ok := response["choices"].([]interface{})
	if !ok || len(choices) == 0 {
		s.streamGenericResponse(w, flusher, responseBody)
		return
	}

	choice := choices[0].(map[string]interface{})
	message, ok := choice["message"].(map[string]interface{})
	if !ok {
		s.streamGenericResponse(w, flusher, responseBody)
		return
	}

	content, ok := message["content"].(string)
	if !ok {
		s.streamGenericResponse(w, flusher, responseBody)
		return
	}

	// Stream the content as OpenAI chunks
	s.streamOpenAIContent(w, flusher, content, response)
}

// streamOpenAIContent streams content in OpenAI format
func (s *Streamer) streamOpenAIContent(w http.ResponseWriter, flusher http.Flusher, content string, originalResponse map[string]interface{}) {
	words := strings.Fields(content)
	
	for i, word := range words {
		chunk := map[string]interface{}{
			"id":      originalResponse["id"],
			"object":  "chat.completion.chunk",
			"created": originalResponse["created"],
			"model":   originalResponse["model"],
			"choices": []interface{}{
				map[string]interface{}{
					"index": 0,
					"delta": map[string]interface{}{
						"content": word + " ",
					},
					"finish_reason": nil,
				},
			},
		}

		// Send the chunk
		s.writeSSEChunk(w, chunk)
		if flusher != nil {
			flusher.Flush()
		}

		// Add delay to simulate streaming
		if i < len(words)-1 {
			time.Sleep(s.chunkDelay)
		}
	}

	// Send final chunk with finish_reason
	finalChunk := map[string]interface{}{
		"id":      originalResponse["id"],
		"object":  "chat.completion.chunk",
		"created": originalResponse["created"],
		"model":   originalResponse["model"],
		"choices": []interface{}{
			map[string]interface{}{
				"index":         0,
				"delta":         map[string]interface{}{},
				"finish_reason": "stop",
			},
		},
	}

	s.writeSSEChunk(w, finalChunk)
	if flusher != nil {
		flusher.Flush()
	}

	// Send [DONE] marker
	fmt.Fprintf(w, "data: [DONE]\n\n")
	if flusher != nil {
		flusher.Flush()
	}
}

// streamGoogleResponse streams Google Gemini response
func (s *Streamer) streamGoogleResponse(w http.ResponseWriter, flusher http.Flusher, responseBody []byte) {
	var response map[string]interface{}
	if err := json.Unmarshal(responseBody, &response); err != nil {
		log.Printf("Failed to parse Google response: %v", err)
		s.streamGenericResponse(w, flusher, responseBody)
		return
	}

	// Extract content from Google response
	candidates, ok := response["candidates"].([]interface{})
	if !ok || len(candidates) == 0 {
		s.streamGenericResponse(w, flusher, responseBody)
		return
	}

	candidate := candidates[0].(map[string]interface{})
	content, ok := candidate["content"].(map[string]interface{})
	if !ok {
		s.streamGenericResponse(w, flusher, responseBody)
		return
	}

	parts, ok := content["parts"].([]interface{})
	if !ok || len(parts) == 0 {
		s.streamGenericResponse(w, flusher, responseBody)
		return
	}

	part := parts[0].(map[string]interface{})
	text, ok := part["text"].(string)
	if !ok {
		s.streamGenericResponse(w, flusher, responseBody)
		return
	}

	// Stream as Google-style chunks
	s.streamGoogleContent(w, flusher, text)
}

// streamGoogleContent streams content in Google format
func (s *Streamer) streamGoogleContent(w http.ResponseWriter, flusher http.Flusher, content string) {
	words := strings.Fields(content)
	
	for i, word := range words {
		chunk := map[string]interface{}{
			"candidates": []interface{}{
				map[string]interface{}{
					"content": map[string]interface{}{
						"parts": []interface{}{
							map[string]interface{}{
								"text": word + " ",
							},
						},
						"role": "model",
					},
					"finishReason": nil,
				},
			},
		}

		if i == len(words)-1 {
			// Set finish reason for last chunk
			chunk["candidates"].([]interface{})[0].(map[string]interface{})["finishReason"] = "STOP"
		}

		s.writeSSEChunk(w, chunk)
		if flusher != nil {
			flusher.Flush()
		}

		if i < len(words)-1 {
			time.Sleep(s.chunkDelay)
		}
	}
}

// streamAnthropicResponse streams Anthropic Claude response
func (s *Streamer) streamAnthropicResponse(w http.ResponseWriter, flusher http.Flusher, responseBody []byte) {
	var response map[string]interface{}
	if err := json.Unmarshal(responseBody, &response); err != nil {
		log.Printf("Failed to parse Anthropic response: %v", err)
		s.streamGenericResponse(w, flusher, responseBody)
		return
	}

	// Extract content from Anthropic response
	content, ok := response["content"].([]interface{})
	if !ok || len(content) == 0 {
		s.streamGenericResponse(w, flusher, responseBody)
		return
	}

	textContent := content[0].(map[string]interface{})
	text, ok := textContent["text"].(string)
	if !ok {
		s.streamGenericResponse(w, flusher, responseBody)
		return
	}

	// Stream as Anthropic-style chunks
	s.streamAnthropicContent(w, flusher, text, response)
}

// streamAnthropicContent streams content in Anthropic format
func (s *Streamer) streamAnthropicContent(w http.ResponseWriter, flusher http.Flusher, content string, originalResponse map[string]interface{}) {
	// Send message start event
	startEvent := map[string]interface{}{
		"type": "message_start",
		"message": map[string]interface{}{
			"id":    originalResponse["id"],
			"type":  "message",
			"role":  "assistant",
			"model": originalResponse["model"],
		},
	}
	s.writeSSEEvent(w, "message_start", startEvent)

	// Send content block start
	blockStart := map[string]interface{}{
		"type":  "content_block_start",
		"index": 0,
		"content_block": map[string]interface{}{
			"type": "text",
			"text": "",
		},
	}
	s.writeSSEEvent(w, "content_block_start", blockStart)

	// Stream content as deltas
	words := strings.Fields(content)
	for i, word := range words {
		delta := map[string]interface{}{
			"type":  "content_block_delta",
			"index": 0,
			"delta": map[string]interface{}{
				"type": "text_delta",
				"text": word + " ",
			},
		}

		s.writeSSEEvent(w, "content_block_delta", delta)
		if flusher != nil {
			flusher.Flush()
		}

		if i < len(words)-1 {
			time.Sleep(s.chunkDelay)
		}
	}

	// Send content block stop
	blockStop := map[string]interface{}{
		"type":  "content_block_stop",
		"index": 0,
	}
	s.writeSSEEvent(w, "content_block_stop", blockStop)

	// Send message stop
	messageStop := map[string]interface{}{
		"type": "message_stop",
	}
	s.writeSSEEvent(w, "message_stop", messageStop)

	if flusher != nil {
		flusher.Flush()
	}
}

// streamGenericResponse streams any response as generic chunks
func (s *Streamer) streamGenericResponse(w http.ResponseWriter, flusher http.Flusher, responseBody []byte) {
	// Try to parse as JSON and extract any text content
	var response map[string]interface{}
	if err := json.Unmarshal(responseBody, &response); err != nil {
		// If not JSON, stream as plain text
		s.streamPlainText(w, flusher, string(responseBody))
		return
	}

	// Try to find text content in the response
	if text := s.extractTextFromResponse(response); text != "" {
		s.streamPlainText(w, flusher, text)
	} else {
		// Stream the entire response as one chunk
		s.writeSSEChunk(w, response)
		if flusher != nil {
			flusher.Flush()
		}
	}
}

// streamPlainText streams plain text content
func (s *Streamer) streamPlainText(w http.ResponseWriter, flusher http.Flusher, text string) {
	words := strings.Fields(text)
	
	for i, word := range words {
		chunk := map[string]interface{}{
			"text": word + " ",
		}

		s.writeSSEChunk(w, chunk)
		if flusher != nil {
			flusher.Flush()
		}

		if i < len(words)-1 {
			time.Sleep(s.chunkDelay)
		}
	}
}

// extractTextFromResponse tries to extract text content from a response
func (s *Streamer) extractTextFromResponse(response map[string]interface{}) string {
	// Common patterns for extracting text from different API responses
	textFields := [][]string{
		{"content", "0", "text"},          // Anthropic-style
		{"choices", "0", "message", "content"}, // OpenAI-style
		{"candidates", "0", "content", "parts", "0", "text"}, // Google-style
	}

	for _, path := range textFields {
		if text := s.getNestedString(response, path); text != "" {
			return text
		}
	}

	return ""
}

// getNestedString extracts a string value from nested map structure
func (s *Streamer) getNestedString(data interface{}, path []string) string {
	current := data
	
	for _, key := range path {
		switch v := current.(type) {
		case map[string]interface{}:
			current = v[key]
		case []interface{}:
			// Handle array index
			if idx, err := strconv.Atoi(key); err == nil && idx >= 0 && idx < len(v) {
				current = v[idx]
			} else {
				return ""
			}
		default:
			return ""
		}
		
		if current == nil {
			return ""
		}
	}
	
	if str, ok := current.(string); ok {
		return str
	}
	
	return ""
}

// writeSSEChunk writes a Server-Sent Event chunk
func (s *Streamer) writeSSEChunk(w http.ResponseWriter, data interface{}) {
	jsonData, _ := json.Marshal(data)
	fmt.Fprintf(w, "data: %s\n\n", jsonData)
}

// writeSSEEvent writes a Server-Sent Event with event type
func (s *Streamer) writeSSEEvent(w http.ResponseWriter, eventType string, data interface{}) {
	jsonData, _ := json.Marshal(data)
	fmt.Fprintf(w, "event: %s\ndata: %s\n\n", eventType, jsonData)
}