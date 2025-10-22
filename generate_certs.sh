#!/bin/bash
echo "--- Generating mTLS Certificates for Securitas (Final Fix) ---"

# 1. Create directory for certificates and move into it
mkdir -p certs
cd certs

# 2. Create the OpenSSL configuration template file
cat > openssl_subject.conf <<EOF
[ req ]
distinguished_name = dn
prompt = no

[ dn ]
CN = SubjectNamePlaceholder
O = Securitas
C = US
EOF

# --- 3. Generate CA Key and Certificate ---
echo "3. Generating CA key and certificate..."
# Use the config file, substituting the placeholder with the CA name
sed 's/SubjectNamePlaceholder/SecuritasCA/' openssl_subject.conf > ca.conf
openssl req -new -x509 -days 365 -nodes -keyout ca.key -out ca.crt -config ca.conf -batch

# --- 4. Generate Server Key and CSR ---
echo "4. Generating Server key and CSR..."
# Use the config file, substituting the placeholder with the Server name
sed 's/SubjectNamePlaceholder/localhost/' openssl_subject.conf > server.conf
openssl req -new -nodes -keyout server.key -out server.csr -config server.conf -batch

# 5. Sign the Server Certificate using the CA
echo "5. Signing Server certificate..."
openssl x509 -req -in server.csr -days 365 -CA ca.crt -CAkey ca.key -CAcreateserial -out server.crt

# --- 6. Generate Client Key and CSR ---
echo "6. Generating Client key and CSR (used for testing ingestion)..."
# Use the config file, substituting the placeholder with the Client name
sed 's/SubjectNamePlaceholder/client.api-gateway/' openssl_subject.conf > client.conf
openssl req -new -nodes -keyout client.key -out client.csr -config client.conf -batch

# 7. Sign the Client Certificate using the CA
echo "7. Signing Client certificate..."
openssl x509 -req -in client.csr -days 365 -CA ca.crt -CAkey ca.key -CAcreateserial -out client.crt

# Cleanup temporary files (config and CSR files)
echo "8. Cleaning up temporary files..."
rm -f *.csr *.srl *.conf openssl_subject.conf

echo "--- mTLS Certificate Generation Complete in 'certs/' directory. ---"
