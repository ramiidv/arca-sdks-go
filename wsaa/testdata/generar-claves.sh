#!/bin/sh
# Claves PKCS#8 encriptadas con openssl a partir de key.pem (solo para tests).
set -eu
cd "$(dirname "$0")"
openssl pkcs8 -topk8 -in key.pem -out key-enc-openssl-aes256.pem -v2 aes-256-cbc -passout pass:secreto
openssl pkcs8 -topk8 -in key.pem -out key-enc-openssl-des3.pem -v2 des3 -v2prf hmacWithSHA1 -passout pass:secreto
