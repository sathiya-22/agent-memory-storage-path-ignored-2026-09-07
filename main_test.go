package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/gorilla/mux"
)

func TestStoreAndGetMemoryHandler(t *testing.T) {
	tmpDir, err := ioutil.TempDir("", "memory_test_*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	MemoryStoragePath = tmpDir

	router := mux.NewRouter()
	router.HandleFunc("/memory/{agentID}", storeMemoryHandler).Methods("POST")
	router.HandleFunc("/memory/{agentID}", getAgentMemoryHandler).Methods("GET")

	// 1. Store memory
	payload := map[string]interface{}{
		"event":   "test_event",
		"content": "Hello AutoScout",
	}
	jsonBody, _ := json.Marshal(payload)

	req := httptest.NewRequest("POST", "/memory/test_agent", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Errorf("Expected status 201 Created, got %d. Response: %s", rec.Code, rec.Body.String())
	}

	var storeResp map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &storeResp); err != nil {
		t.Fatalf("Failed to unmarshal store response: %v", err)
	}

	memoryID := storeResp["memoryID"]
	if memoryID == "" {
		t.Error("Expected memoryID in response, got empty string")
	}

	// Verify file was written to the correct path
	expectedFilePath := filepath.Join(tmpDir, "test_agent", memoryID+".json")
	if _, err := os.Stat(expectedFilePath); os.IsNotExist(err) {
		t.Errorf("Expected memory file to exist at %s, but it does not", expectedFilePath)
	}

	// 2. Retrieve agent memory
	reqGet := httptest.NewRequest("GET", "/memory/test_agent", nil)
	recGet := httptest.NewRecorder()

	router.ServeHTTP(recGet, reqGet)

	if recGet.Code != http.StatusOK {
		t.Errorf("Expected status 200 OK, got %d. Response: %s", recGet.Code, recGet.Body.String())
	}

	var entries []MemoryEntry
	if err := json.Unmarshal(recGet.Body.Bytes(), &entries); err != nil {
		t.Fatalf("Failed to unmarshal retrieved memories: %v", err)
	}

	if len(entries) != 1 {
		t.Errorf("Expected 1 memory entry, got %d", len(entries))
	}

	if entries[0].ID != memoryID {
		t.Errorf("Expected memory ID %s, got %s", memoryID, entries[0].ID)
	}
}

func TestDeleteMemoryHandler(t *testing.T) {
	tmpDir, err := ioutil.TempDir("", "memory_del_test_*")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	MemoryStoragePath = tmpDir

	router := mux.NewRouter()
	router.HandleFunc("/memory/{agentID}", storeMemoryHandler).Methods("POST")
	router.HandleFunc("/memory/{agentID}", deleteAgentMemoryHandler).Methods("DELETE")

	// Store a memory first
	payload := map[string]interface{}{"event": "delete_me"}
	jsonBody, _ := json.Marshal(payload)
	req := httptest.NewRequest("POST", "/memory/agent_del", bytes.NewBuffer(jsonBody))
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	// Delete agent memory
	reqDel := httptest.NewRequest("DELETE", "/memory/agent_del", nil)
	recDel := httptest.NewRecorder()
	router.ServeHTTP(recDel, reqDel)

	if recDel.Code != http.StatusOK {
		t.Errorf("Expected status 200 OK on delete, got %d", recDel.Code)
	}

	agentDir := filepath.Join(tmpDir, "agent_del")
	if _, err := os.Stat(agentDir); !os.IsNotExist(err) {
		t.Error("Expected agent directory to be removed after deletion")
	}
}
