#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
OUT_DIR="${ROOT_DIR}/dist/mcpb/out"
CERT_DIR="${ROOT_DIR}/dist/mcpb/signing"

usage() {
  cat <<'EOF'
Usage: sign-mcpb.sh [bundle.mcpb]

Signs an existing MCPB bundle. By default it signs the newest bundle in dist/mcpb/out
and writes a sibling file with a -signed suffix.

Environment variables:
  MCPB_CERT                Path to PEM certificate
  MCPB_KEY                 Path to PEM private key
  MCPB_INTERMEDIATES       Space-separated PEM intermediate cert paths
  MCPB_SELF_SIGNED=1       Generate and use a local self-signed development cert
  MCPB_SIGN_SUBJECT        OpenSSL subject for self-signed cert

Examples:
  ./scripts/sign-mcpb.sh
  MCPB_SELF_SIGNED=1 ./scripts/sign-mcpb.sh
  MCPB_CERT=cert.pem MCPB_KEY=key.pem ./scripts/sign-mcpb.sh dist/mcpb/out/gog-mcp-1.2.3.mcpb
EOF
}

if [[ "${1:-}" == "--help" || "${1:-}" == "-h" ]]; then
  usage
  exit 0
fi

latest_bundle() {
  find "${OUT_DIR}" -maxdepth 1 -type f -name '*.mcpb' ! -name '*-signed.mcpb' ! -name 'test-sign*.mcpb' | sort | tail -n 1
}

generate_self_signed() {
  mkdir -p "${CERT_DIR}"
  local cert="${CERT_DIR}/self-signed-cert.pem"
  local key="${CERT_DIR}/self-signed-key.pem"
  local subject="${MCPB_SIGN_SUBJECT:-/CN=gog-mcp Development Signer/O=gog-mcp Development}"

  if [[ ! -f "${cert}" || ! -f "${key}" ]]; then
    echo "Generating self-signed development certificate"
    openssl req -x509 -newkey rsa:4096 -sha256 -nodes \
      -keyout "${key}" \
      -out "${cert}" \
      -days 3650 \
      -subj "${subject}" \
      -addext "basicConstraints=critical,CA:TRUE" \
      -addext "keyUsage=critical,digitalSignature,keyCertSign" \
      -addext "extendedKeyUsage=codeSigning" >/dev/null 2>&1
  fi

  MCPB_CERT="${cert}"
  MCPB_KEY="${key}"
}

BUNDLE_PATH="${1:-$(latest_bundle)}"
if [[ -z "${BUNDLE_PATH}" || ! -f "${BUNDLE_PATH}" ]]; then
  echo "No MCPB bundle found to sign" >&2
  exit 1
fi

if [[ "${MCPB_SELF_SIGNED:-0}" == "1" ]]; then
  generate_self_signed
fi

CERT_PATH="${MCPB_CERT:-}"
KEY_PATH="${MCPB_KEY:-}"
if [[ -z "${CERT_PATH}" || -z "${KEY_PATH}" ]]; then
  echo "Set MCPB_CERT and MCPB_KEY, or use MCPB_SELF_SIGNED=1" >&2
  exit 1
fi

if [[ ! -f "${CERT_PATH}" || ! -f "${KEY_PATH}" ]]; then
  echo "Certificate or key file not found" >&2
  exit 1
fi

SIGNED_PATH="${BUNDLE_PATH%.mcpb}-signed.mcpb"
cp "${BUNDLE_PATH}" "${SIGNED_PATH}"

before_size="$(wc -c < "${SIGNED_PATH}")"
cmd=(npx -y @anthropic-ai/mcpb sign --cert "${CERT_PATH}" --key "${KEY_PATH}")
if [[ -n "${MCPB_INTERMEDIATES:-}" ]]; then
  # shellcheck disable=SC2206
  intermediates=( ${MCPB_INTERMEDIATES} )
  cmd+=(--intermediate "${intermediates[@]}")
fi
cmd+=("${SIGNED_PATH}")

echo "Signing ${SIGNED_PATH##*/}"
"${cmd[@]}"
after_size="$(wc -c < "${SIGNED_PATH}")"

echo "Signed bundle written to ${SIGNED_PATH}"
echo "Size delta: $((after_size - before_size)) bytes"

set +e
verify_output="$(npx -y @anthropic-ai/mcpb verify "${SIGNED_PATH}" 2>&1)"
verify_status=$?
set -e

if [[ ${verify_status} -eq 0 ]]; then
  echo "${verify_output}"
  exit 0
fi

echo "${verify_output}"
echo
echo "Warning: MCPB verification did not accept the certificate chain."
echo "This is expected for untrusted or self-signed certificates."
echo "Use a trusted code-signing certificate, or import the signer into the local trust store used for code-signing verification."
