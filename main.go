package main

import (
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"sync"
	"time"
)

const (
	// The HTTP port where the service listens with mTLS enabled
	serverPort = "8443"
	// Kafka is assumed to be running via docker-compose on the default port
	kafkaAddress = "localhost:9092" 
)

// --- 1. Security Event Schema ---

// SecurityEvent represents a structured log artifact.
type SecurityEvent struct {
	Timestamp   time.Time `json:"timestamp"`
	Source      string    `json:"source"`
	EventType   string    `json:"event_type"`
	Description string    `json:"description"`
	// MerkleRoot is the final calculated hash of the log chain 
	// at the time of ingestion, ensuring integrity.
	MerkleRoot string `json:"merkle_root"` 
}

// --- 2. Merkle Tree Implementation (Core Cryptographic Logic) ---

type MerkleLeaf []byte
type MerkleTree struct {
	Root  MerkleLeaf
	mu    sync.Mutex 
	Leaves []MerkleLeaf
}

var AuditLog = &MerkleTree{} 

// NewLeaf creates a hashed leaf from raw event data.
func NewLeaf(data []byte) MerkleLeaf {
	h := sha256.New()
	h.Write(data)
	return h.Sum(nil)
}

// CalculateRoot computes the Merkle Root hash for the current set of leaves.
func (t *MerkleTree) CalculateRoot() {
	if len(t.Leaves) == 0 {
		t.Root = nil
		return
	}

	currentLevel := t.Leaves
	if len(currentLevel)%2 != 0 {
		currentLevel = append(currentLevel, currentLevel[len(currentLevel)-1])
	}
    
	for len(currentLevel) > 1 {
		nextLevel := make([]MerkleLeaf, 0, len(currentLevel)/2)
		for i := 0; i < len(currentLevel); i += 2 {
			combined := append(currentLevel[i], currentLevel[i+1]...)
			h := sha256.New()
			h.Write(combined)
			nextLevel = append(nextLevel, h.Sum(nil))
		}
		currentLevel = nextLevel
		if len(currentLevel)%2 != 0 && len(currentLevel) > 1 {
			currentLevel = append(currentLevel, currentLevel[len(currentLevel)-1])
		}
	}

	t.Root = currentLevel[0]
}

// ProcessEvent is the core ingestion function: hash, append, recalculate root.
func (t *MerkleTree) ProcessEvent(eventData []byte) {
	t.mu.Lock()
	defer t.mu.Unlock()

	newLeaf := NewLeaf(eventData)
	t.Leaves = append(t.Leaves, newLeaf)
	t.CalculateRoot() 
}

// --- 3. Kafka Producer Simulation ---

// This function simulates sending the cryptographically verified event to Kafka.
// In a real application, you would initialize a Kafka producer client here
// and use the send function provided by the Kafka library.
func sendToKafka(event SecurityEvent) error {
	payload, _ := json.Marshal(event)
	
	// Print the output payload, indicating successful stream processing
	log.Printf("[Kafka Producer] Sent to %s | Type: %s | Root: %s | Bytes: %d", 
		kafkaAddress, event.EventType, event.MerkleRoot[:8], len(payload))
	
	// Simulate success for demonstration
	return nil
}

// --- 4. HTTP Handler and mTLS Configuration ---

// ingestHandler processes incoming security events.
// This endpoint is protected by mTLS, only allowing clients with valid certificates.
func ingestHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	// Read raw JSON body for hashing
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Could not read request body", http.StatusBadRequest)
		return
	}
	
	var event SecurityEvent
	if err := json.Unmarshal(body, &event); err != nil {
		http.Error(w, "Invalid JSON format", http.StatusBadRequest)
		return
	}

	// 1. Add event to Merkle Tree for verification
	AuditLog.ProcessEvent(body)

	// 2. Update the event with the new tamper-proof Merkle Root
	event.Timestamp = time.Now().In(time.UTC)
	event.MerkleRoot = hex.EncodeToString(AuditLog.Root)
	
	// 3. Send the verified event to the Kafka stream
	if err := sendToKafka(event); err != nil {
		log.Printf("Failed to send event to Kafka: %v", err)
		http.Error(w, "Internal stream processing error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusAccepted)
	fmt.Fprintf(w, "Event ingested and verified. Merkle Root updated: %s", event.MerkleRoot)
}

// loadCertificates loads the CA, Server Cert, and Server Key for mTLS.
func loadCertificates() (*tls.Config, error) {
	// 1. Load Server Certificate and Key
	serverCert, err := tls.LoadX509KeyPair("certs/server.crt", "certs/server.key")
	if err != nil {
		return nil, fmt.Errorf("failed to load server key pair: %v", err)
	}

	// 2. Load CA Certificate Pool (Trust store for clients)
	caCert, err := os.ReadFile("certs/ca.crt")
	if err != nil {
		return nil, fmt.Errorf("failed to load CA certificate: %v", err)
	}
	caCertPool := x509.NewCertPool()
	caCertPool.AppendCertsFromPEM(caCert)

	// 3. Configure TLS with mTLS enforcement
	tlsConfig := &tls.Config{
		Certificates: []tls.Certificate{serverCert},
		// CRITICAL: Require and verify client certificate (mTLS)
		ClientAuth:   tls.RequireAndVerifyClientCert, 
		ClientCAs:    caCertPool,
		MinVersion:   tls.VersionTLS12,
	}
	return tlsConfig, nil
}


func main() {
	// 1. Load mTLS configuration
	tlsConfig, err := loadCertificates()
	if err != nil {
		log.Fatalf("Fatal: Cannot start service without valid mTLS setup: %v", err)
	}

	// 2. Setup HTTP Router
	router := http.NewServeMux()
	router.HandleFunc("/ingest", ingestHandler)
	router.HandleFunc("/status", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Securitas Service is running. Total events logged: %d", len(AuditLog.Leaves))
	})

	// 3. Create the TLS Server
	server := &http.Server{
		Addr:      fmt.Sprintf(":%s", serverPort),
		Handler:   router,
		TLSConfig: tlsConfig,
	}

	log.Printf("Securitas Platform (mTLS-Enabled) starting on https://localhost:%s", serverPort)
	log.Printf("Current Merkle Root: %s", hex.EncodeToString(AuditLog.Root))

	// 4. Start the server (using ListenAndServeTLS)
	if err := server.ListenAndServeTLS("", ""); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
