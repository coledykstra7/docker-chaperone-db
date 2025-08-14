package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandleLogs(t *testing.T) {
	// Sample batch payload
	payload := `[{
		"userId": "testuser",
		"logs": [
			{"url": "https://test.com", "method": "GET", "status": 200, "timestamp": "2025-08-14T12:00:00Z"}
		]
	}]`

       req := httptest.NewRequest("POST", "/logs", bytes.NewBufferString(payload))
       req.Header.Set("Content-Type", "application/json")
       w := httptest.NewRecorder()

       // Pass nil for DynamoDB client to skip DB writes in test
       handleLogsWithDB(nil, w, req)

       resp := w.Result()
       if resp.StatusCode != http.StatusOK {
	       t.Errorf("Expected status 200, got %d", resp.StatusCode)
       }
}
