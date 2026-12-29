#!/bin/bash
# Builds dist/ruamflow-agent_<version>_<arch>.deb. Needs libpcsclite-dev.
set -euo pipefail
cd "$(dirname "$0")/../.."
export VERSION=$1 ARCH=$(go env GOARCH); key=${2:-}
mkdir -p dist
go build -trimpath -ldflags "-s -w -X main.version=$VERSION -X github.com/ruamflow/agent/internal/update.PublicKey=$key" -o dist/ruamflow-agent ./cmd/ruamflow-agent
go run ./tools/licences ./cmd/ruamflow-agent > dist/THIRD_PARTY_LICENCES.txt
go run github.com/goreleaser/nfpm/v2/cmd/nfpm@v2.43.4 package -f packaging/linux/nfpm.yaml -p deb -t "dist/ruamflow-agent_${VERSION}_$ARCH.deb"
