#!/usr/bin/env bash

set -Eeuo pipefail

APP_NAME="minikube-doctor"
CMD_PATH="./cmd/mkdoctor"
OUTPUT_DIR="./dist"

SUPPORTED_PLATFORMS=(
    "linux/amd64"
    "linux/arm64"
    "darwin/amd64"
    "darwin/arm64"
    "windows/amd64"
    "windows/arm64"
)

log() {
    printf '[release] %s\n' "$1"
}

error() {
    printf '[release] ERROR: %s\n' "$1" >&2
    exit 1
}

usage() {
    cat <<EOF
Usage:
  ./scripts/release.sh <version>

Example:
  ./scripts/release.sh 0.1.0

Supported platforms:
EOF

    printf '  %s\n' "${SUPPORTED_PLATFORMS[@]}"
}

validate_version() {
    local version="$1"

    if [[ ! "$version" =~ ^v?[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?(\+[0-9A-Za-z.-]+)?$ ]]; then
        error "invalid version: $version"
    fi
}

build_binary() {
    local version="$1"
    local goos="$2"
    local goarch="$3"

    local platform="${goos}_${goarch}"
    local extension=""

    if [[ "$goos" == "windows" ]]; then
        extension=".exe"
    fi

    local filename="${APP_NAME}_${version}_${platform}${extension}"
    local output_path="${OUTPUT_DIR}/${filename}"

    log "Building ${filename}"

    GOOS="$goos" \
    GOARCH="$goarch" \
    CGO_ENABLED=0 \
    go build \
        -trimpath \
        -ldflags="-s -w -X main.version=${version}" \
        -o "$output_path" \
        "$CMD_PATH"

    log "Created ${output_path}"
}

generate_checksums() {
    local checksum_file="${OUTPUT_DIR}/checksums.txt"

    log "Generating checksums"

    if command -v sha256sum >/dev/null 2>&1; then
        (
            cd "$OUTPUT_DIR"
            sha256sum ./* > checksums.txt
        )
    elif command -v shasum >/dev/null 2>&1; then
        (
            cd "$OUTPUT_DIR"
            shasum -a 256 ./* > checksums.txt
        )
    else
        error "sha256sum or shasum is required"
    fi

    log "Checksums saved to ${checksum_file}"
}

main() {
    if [[ $# -ne 1 ]]; then
        usage
        exit 1
    fi

    local version="$1"

    validate_version "$version"

    command -v go >/dev/null 2>&1 || error "Go is not installed"

    [[ -f "go.mod" ]] || error "run this script from the project root"

    rm -rf "$OUTPUT_DIR"
    mkdir -p "$OUTPUT_DIR"

    log "Starting release build for ${APP_NAME} ${version}"

    for platform in "${SUPPORTED_PLATFORMS[@]}"; do
        IFS='/' read -r goos goarch <<< "$platform"
        build_binary "$version" "$goos" "$goarch"
    done

    generate_checksums

    log "Release artifacts generated successfully"
}

main "$@"
