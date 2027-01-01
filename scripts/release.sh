#!/bin/sh
set -eu
export CGO_ENABLED=0
mkdir -p .release
for target in windows/amd64 windows/386 linux/amd64 linux/386 linux/arm5 linux/arm6 linux/arm7 darwin/amd64 darwin/arm64; do
  GOOS=${target%/*}
  arch=${target#*/}
  GOARCH=$arch
  unset GOARM
  case "$arch" in
    arm[567]) GOARCH=arm; export GOARM=${arch#arm} ;;
  esac
  export GOOS GOARCH
  output=".release/mediasummon_${GOOS}_${arch}"
  go build -mod=readonly -buildvcs=false -trimpath -o "$output" .
  test -s "$output"
  printf '%s\n' "$target"
done
