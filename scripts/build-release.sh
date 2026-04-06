#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
DIST_DIR="${ROOT_DIR}/dist/releases"
BIN_DIR="${DIST_DIR}/raw"

resolve_version() {
  if [[ -n "${VERSION:-}" ]]; then
    printf '%s' "${VERSION#v}"
    return
  fi

  if git -C "${ROOT_DIR}" describe --tags --exact-match >/dev/null 2>&1; then
    git -C "${ROOT_DIR}" describe --tags --exact-match | sed 's/^v//'
    return
  fi

  local sha
  sha="$(git -C "${ROOT_DIR}" rev-parse --short HEAD 2>/dev/null || printf 'dev')"
  printf '0.0.0-dev+%s' "${sha}"
}

VERSION_VALUE="$(resolve_version)"
mkdir -p "${DIST_DIR}" "${BIN_DIR}"
rm -f "${DIST_DIR}"/gog-mcp_* "${DIST_DIR}/checksums.txt"

targets=(
  "darwin amd64"
  "darwin arm64"
  "linux amd64"
  "linux arm64"
  "windows amd64"
)

artifacts=()
for target in "${targets[@]}"; do
  read -r goos goarch <<<"${target}"
  base="gog-mcp_${VERSION_VALUE}_${goos}_${goarch}"
  bin_name="gog-mcp"
  if [[ "${goos}" == "windows" ]]; then
    bin_name="${bin_name}.exe"
  fi

  raw_path="${BIN_DIR}/${base}/${bin_name}"
  mkdir -p "$(dirname "${raw_path}")"
  echo "Building ${goos}/${goarch}"
  GOOS="${goos}" GOARCH="${goarch}" CGO_ENABLED=0 \
    go build -trimpath -ldflags="-s -w -X main.version=${VERSION_VALUE}" \
    -o "${raw_path}" ./cmd/gog-mcp

  if [[ "${goos}" == "windows" ]]; then
    archive="${DIST_DIR}/${base}.zip"
    (
      cd "$(dirname "${raw_path}")"
      zip -q -9 "${archive}" "${bin_name}"
    )
  else
    archive="${DIST_DIR}/${base}.tar.gz"
    tar -C "$(dirname "${raw_path}")" -czf "${archive}" "${bin_name}"
  fi
  artifacts+=("${archive}")
done

(
  cd "${DIST_DIR}"
  shasum -a 256 "${artifacts[@]##${DIST_DIR}/}" > checksums.txt
)

echo "Release artifacts written to ${DIST_DIR}"

