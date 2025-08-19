#!/bin/bash

# Generate self-signed SSL certificate for development
# Usage: ./scripts/generate-ssl-cert.sh [domain]

DOMAIN=${1:-localhost}
CERT_DIR="./certs"
DAYS=365

# Create certs directory if it doesn't exist
mkdir -p $CERT_DIR

echo "Generating self-signed SSL certificate for domain: $DOMAIN"

# Generate private key
openssl genrsa -out $CERT_DIR/gomailbox.key 2048

# Generate certificate signing request
openssl req -new -key $CERT_DIR/gomailbox.key -out $CERT_DIR/gomailbox.csr -subj "/C=US/ST=State/L=City/O=Organization/CN=$DOMAIN"

# Generate self-signed certificate
openssl x509 -req -in $CERT_DIR/gomailbox.csr -signkey $CERT_DIR/gomailbox.key -out $CERT_DIR/gomailbox.crt -days $DAYS

# Set proper permissions
chmod 600 $CERT_DIR/gomailbox.key
chmod 644 $CERT_DIR/gomailbox.crt

# Clean up CSR
rm $CERT_DIR/gomailbox.csr

echo "SSL certificate generated:"
echo "  Certificate: $CERT_DIR/gomailbox.crt"
echo "  Private Key: $CERT_DIR/gomailbox.key"
echo ""
echo "To enable HTTPS, update your config:"
echo "  server:"
echo "    tlsEnabled: true"
echo "    tlsCertPath: \"$(pwd)/$CERT_DIR/gomailbox.crt\""
echo "    tlsKeyPath: \"$(pwd)/$CERT_DIR/gomailbox.key\""