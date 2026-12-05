#!/usr/bin/env bash
# Runs inside the dev container with --network=none (see scripts/podman.sh).
# Only loopback/intra/local transports are available; nothing can reach the
# local network.
set -euo pipefail
GO_DIR=/work/robotraconteur_go
cd "$GO_DIR"
export CGO_ENABLED=1
# native libraries from scripts/build.sh (robotraconteur-go.pc)
export PKG_CONFIG_PATH=$GO_DIR/build/install/lib/pkgconfig${PKG_CONFIG_PATH:+:$PKG_CONFIG_PATH}
# Keep link/compile parallelism bounded on small hosts
export GOMAXPROCS=${GOMAXPROCS:-4}
export GOFLAGS="${GOFLAGS:-} -p=2"
# generate Go packages for the upstream test service definitions
scripts/gen_test.sh
# test/ and examples/ are separate modules (go.work), not matched by ./...
PKGS=${*:-./... ./test/... ./examples/...}
# -unsafeptr=false: C++ owned memory (RRBaseArray::void_ptr, SWIG handles) is
# reached through uintptr by design; it is never Go heap memory.
(cd build/go && ctest --output-on-failure)
go vet -unsafeptr=false $PKGS
# test/interop and test/crosscheck run concurrently with C++ test programs on
# the local transport; this also guards against the connector deadlock fixed
# in core 1.3.0 (b5d325c0).
go test -count=1 -timeout 600s $PKGS
