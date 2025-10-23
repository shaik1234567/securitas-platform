# 🛡️ Securitas Platform: Secure Event Ingestion Pipeline

The **Securitas Platform** is a proof-of-concept (PoC) microservice that demonstrates core **security** and **integrity** principles within a distributed event streaming architecture. It securely ingests critical security and audit logs, validates their integrity using a cryptographic **Merkle Tree**, and stages them for downstream processing through a simulated **Kafka** message broker.

---

## 🌟 Key Technologies

| Component    | Technology              | Role                                                                 |
|---------------|-------------------------|----------------------------------------------------------------------|
| Microservice  | Go (Golang)             | High-performance, concurrent server for event ingestion and Merkle Tree logic. |
| Security      | Mutual TLS (mTLS)       | Ensures only authenticated and authorized clients (with valid certificates) can connect. |
| Integrity     | Merkle Tree             | Cryptographically verifies integrity and immutability of all ingested events. |
| Streaming     | Kafka & Zookeeper       | Dockerized environment for distributed event handling (simulated). |
| Deployment    | Docker Compose          | Orchestrates and runs the streaming infrastructure. |

---

## ⚙️ Setup and Execution

### Prerequisites
Ensure the following tools are installed and configured:

- **Go** (latest stable version)
- **Docker** & **Docker Compose**
- **Bash terminal** (e.g., Git Bash on Windows)

---

### 1. Generate Certificates

This step creates the self-signed certificates and keys required for mTLS authentication.

cd /path/to/securitas-platform
./generate_certs.sh

text

**Result:** A new `certs/` folder containing the following files:

certs/
├── ca.crt
├── server.crt
├── server.key
├── client.crt
└── client.key

text

---

### 2. Start Streaming Infrastructure (Kafka/Zookeeper)

Start the supporting distributed components using **Docker Compose**.

docker-compose up -d

text

**Verification:**  
You should see logs confirming `zookeeper` and `kafka` services have started successfully.

---

### 3. Run the Go Microservice

Run the main Go service in a separate terminal (Terminal 2). This service runs in the foreground and accepts secure HTTPS requests.

go run main.go

text

**Expected Output:**

2025/10/23 16:17:57 Securitas Platform (mTLS-Enabled) starting on https://localhost:8443
2025/10/23 16:17:57 Current Merkle Root: [Hash Value]

text

---

## 🧪 Testing and Verification

### 4. Send a Secure Event

Use a third terminal (Terminal 3) to send a secure event via `curl`. The client must authenticate using valid certificates.

cd /path/to/securitas-platform

curl --cacert certs/ca.crt --cert certs/client.crt --key certs/client.key
-X POST "https://localhost:8443/ingest"
-H "Content-Type: application/json"
-k -d '{
"source": "Billing-Service",
"event_type": "SUBSCRIPTION_UPDATE",
"description": "Customer successfully downgraded plan."
}'

text

**Expected Output in Terminal 2 (Go service):**

2025/10/23 16:49:30 Event received: {...}
2025/10/23 16:49:30 Event successfully hashed and added to Merkle Tree.
2025/10/23 16:49:30 New Merkle Root: [A unique cryptographic hash value]
2025/10/23 16:49:30 (Kafka Simulated) Sending event to topic 'security-events'...

text

---

## 🛑 Cleanup

To gracefully stop all services and containers:

**Stop the Go service (Terminal 2):**
Ctrl + C

text

**Tear down Docker containers (Terminal 1):**
docker-compose down

text

---

## 📄 Notes

- This PoC simulates the Kafka publishing layer. In a production system, the Kafka producer integration would be fully enabled.
- All communications use TLS for confidentiality and integrity.
- The Merkle Tree ensures that no event can be tampered with undetected.

---
