package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

// MemoryEntry represents a single piece of agent memory.
type MemoryEntry struct {
	ID        string    `json:"id"`
	Timestamp time.Time `json:"timestamp"`
	Content   json.RawMessage `json:"content"` // Use RawMessage to store arbitrary JSON
}

// MemoryStoragePath is the base directory for all agent memories.
var MemoryStoragePath string

func main() {
	defaultPath := "./agent_memory_data"
	flag.StringVar(&MemoryStoragePath, "path", defaultPath, "Base directory for agent memory storage")
	flag.Parse()

	// Ensure the base memory path exists
	if err := os.MkdirAll(MemoryStoragePath, 0755); err != nil {
		log.Fatalf("Failed to create base memory directory %s: %v", MemoryStoragePath, err)
	}

	router := mux.NewRouter()

	router.HandleFunc("/memory/{agentID}", storeMemoryHandler).Methods("POST")
	router.HandleFunc("/memory/{agentID}", getAgentMemoryHandler).Methods("GET")
	router.HandleFunc("/memory/{agentID}/{memoryID}", getSpecificMemoryHandler).Methods("GET")
	router.HandleFunc("/memory/{agentID}", deleteAgentMemoryHandler).Methods("DELETE")
	router.HandleFunc("/memory/{agentID}/{memoryID}", deleteSpecificMemoryHandler).Methods("DELETE")

	log.Printf("Memory Proxy Service starting on :8080. Memory stored at: %s", MemoryStoragePath)
	log.Fatal(http.ListenAndServe(":8080", router))
}

func getAgentMemoryDir(agentID string) string {
	return filepath.Join(MemoryStoragePath, agentID)
}

func storeMemoryHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agentID"]

	body, err := ioutil.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Failed to read request body", http.StatusBadRequest)
		return
	}

	// Validate JSON content
	var rawContent json.RawMessage
	if err := json.Unmarshal(body, &rawContent); err != nil {
		http.Error(w, "Invalid JSON in request body", http.StatusBadRequest)
		return
	}

	memoryID := uuid.New().String()
	timestamp := time.Now().UTC()

	entry := MemoryEntry{
		ID:        memoryID,
		Timestamp: timestamp,
		Content:   rawContent,
	}

	agentDir := getAgentMemoryDir(agentID)
	if err := os.MkdirAll(agentDir, 0755); err != nil {
		http.Error(w, fmt.Sprintf("Failed to create agent directory: %v", err), http.StatusInternalServerError)
		return
	}

	filename := filepath.Join(agentDir, fmt.Sprintf("%s.json", memoryID))
	fileContent, err := json.MarshalIndent(entry, "", "  ")
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to marshal memory entry: %v", err), http.StatusInternalServerError)
		return
	}

	if err := ioutil.WriteFile(filename, fileContent, 0644); err != nil {
		http.Error(w, fmt.Sprintf("Failed to write memory file: %v", err), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"message": "Memory stored successfully", "memoryID": memoryID})
}

func getAgentMemoryHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agentID"]

	agentDir := getAgentMemoryDir(agentID)
	files, err := ioutil.ReadDir(agentDir)
	if err != nil {
		if os.IsNotExist(err) {
			http.Error(w, "Agent memory not found", http.StatusNotFound)
			return
		}
		http.Error(w, fmt.Sprintf("Failed to read agent directory: %v", err), http.StatusInternalServerError)
		return
	}

	var memories []MemoryEntry
	for _, file := range files {
		if !file.IsDir() && strings.HasSuffix(file.Name(), ".json") {
			filePath := filepath.Join(agentDir, file.Name())
			content, err := ioutil.ReadFile(filePath)
			if err != nil {
				log.Printf("Warning: Failed to read memory file %s: %v", filePath, err)
				continue
			}
			var entry MemoryEntry
			if err := json.Unmarshal(content, &entry); err != nil {
				log.Printf("Warning: Failed to unmarshal memory file %s: %v", filePath, err)
				continue
			}
			memories = append(memories, entry)
		}
	}

	// Sort memories by timestamp
	sort.Slice(memories, func(i, j int) bool {
		return memories[i].Timestamp.Before(memories[j].Timestamp)
	})

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(memories)
}

func getSpecificMemoryHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agentID"]
	memoryID := vars["memoryID"]

	agentDir := getAgentMemoryDir(agentID)
	filePath := filepath.Join(agentDir, memoryID) // memoryID is expected to include .json extension

	if !strings.HasSuffix(memoryID, ".json") {
		filePath += ".json"
	}

	content, err := ioutil.ReadFile(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			http.Error(w, "Memory entry not found", http.StatusNotFound)
			return
		}
		http.Error(w, fmt.Sprintf("Failed to read memory file: %v", err), http.StatusInternalServerError)
		return
	}

	var entry MemoryEntry
	if err := json.Unmarshal(content, &entry); err != nil {
		http.Error(w, fmt.Sprintf("Failed to unmarshal memory entry: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(entry)
}

func deleteAgentMemoryHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agentID"]

	agentDir := getAgentMemoryDir(agentID)
	if err := os.RemoveAll(agentDir); err != nil {
		if os.IsNotExist(err) {
			http.Error(w, "Agent memory not found", http.StatusNotFound)
			return
		}
		http.Error(w, fmt.Sprintf("Failed to delete agent memory: %v", err), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Agent memory deleted successfully"})
}

func deleteSpecificMemoryHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agentID"]
	memoryID := vars["memoryID"]

	agentDir := getAgentMemoryDir(agentID)
	filePath := filepath.Join(agentDir, memoryID) // memoryID is expected to include .json extension

	if !strings.HasSuffix(memoryID, ".json") {
		filePath += ".json"
	}

	if err := os.Remove(filePath); err != nil {
		if os.IsNotExist(err) {
			http.Error(w, "Memory entry not found", http.StatusNotFound)
			return
		}
		http.Error(w, fmt.Sprintf("Failed to delete memory entry: %v", err), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Memory entry deleted successfully"})
}
