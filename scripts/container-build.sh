#!/usr/bin/env bash

set -euo pipefail

mode="${1:-}"
out_root="${OUT_ROOT:-/out}"
host_uid="${HOST_UID:-0}"
host_gid="${HOST_GID:-0}"

finish() {
  if [[ -d "${out_root}" ]] && [[ "${host_uid}:${host_gid}" != "0:0" ]]; then
    chown -R "${host_uid}:${host_gid}" "${out_root}"
  fi
}
trap finish EXIT

case "${mode}" in
  format)
    find . -type f -name '*.go' -not -path './build/*' -print0 | xargs -0 gofmt -w
    ;;
  debug)
    out="${out_root}/debug"
    rm -rf "${out}"
    mkdir -p "${out}"
    go build -gcflags="all=-N -l" -o "${out}/milog" .
    go version -m "${out}/milog" > "${out}/build-info.txt"
    (
      cd "${out}"
      sha256sum milog > SHA256SUMS
    )
    ;;
  release)
    version="${VERSION:-dev}"
    source_date_epoch="${SOURCE_DATE_EPOCH:-0}"
    out="${out_root}/release"
    stage="$(mktemp -d)"
    trap 'rm -rf "${stage}"; finish' EXIT

    rm -rf "${out}"
    mkdir -p "${out}" "${stage}/milog/conf"
    go build -trimpath -ldflags="-s -w -buildid=" -o "${out}/milog" .
    go version -m "${out}/milog" > "${out}/build-info.txt"

    cp "${out}/milog" "${stage}/milog/milog"
    cp -R migrations static views "${stage}/milog/"
    cp conf/app.conf conf/db.conf.sample "${stage}/milog/conf/"
    cp README.md "${stage}/milog/"

    archive="milog_${version}_linux_amd64.tar.gz"
    tar \
      --sort=name \
      --mtime="@${source_date_epoch}" \
      --owner=0 \
      --group=0 \
      --numeric-owner \
      -C "${stage}" \
      -czf "${out}/${archive}" \
      milog
    (
      cd "${out}"
      sha256sum milog "${archive}" > SHA256SUMS
    )
    ;;
  test)
    go test -p=1 ./...
    go vet ./...
    ;;
  coverage)
    out="${out_root}/coverage"
    minimum="${COVERAGE_MIN:-80.0}"
    rm -rf "${out}"
    mkdir -p "${out}"
    go test -p=1 -covermode=atomic -coverpkg=./... -coverprofile="${out}/coverage.out" ./...
    go tool cover -func="${out}/coverage.out" | tee "${out}/coverage.txt"
    go tool cover -html="${out}/coverage.out" -o "${out}/coverage.html"
    actual="$(awk '/^total:/ {gsub(/%/, "", $3); print $3}' "${out}/coverage.txt")"
    if ! awk -v actual="${actual}" -v minimum="${minimum}" 'BEGIN { exit !(actual + 0 >= minimum + 0) }'; then
      echo "coverage ${actual}% is below required ${minimum}%" >&2
      exit 1
    fi
    ;;
  race)
    go test -p=1 -race ./...
    ;;
  vuln)
    go run golang.org/x/vuln/cmd/govulncheck@v1.6.0 ./...
    ;;
  *)
    echo "usage: $0 {format|debug|release|test|coverage|race|vuln}" >&2
    exit 2
    ;;
esac
