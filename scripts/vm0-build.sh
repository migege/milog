#!/usr/bin/env bash

set -euo pipefail

target="${1:-}"
case "${target}" in
  format|debug|release|test|coverage|race|vuln|image|all) ;;
  *)
    echo "usage: $0 {format|debug|release|test|coverage|race|vuln|image|all}" >&2
    exit 2
    ;;
esac

host="${MILOG_BUILD_HOST:-vm0}"
project_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

remote_prepare='set -eu
root="$HOME/build/milog"
rm -rf "$root/source.next"
mkdir -p "$root/source.next"'
gt "${host}" "${remote_prepare}"

COPYFILE_DISABLE=1 tar \
  --no-xattrs \
  --exclude=.git \
  --exclude=build \
  --exclude=./conf/db.conf \
  --exclude=./conf/cache.conf \
  -C "${project_root}" \
  -czf - \
  . | gt "${host}" 'tar -xzf - -C "$HOME/build/milog/source.next"'

remote_activate='set -eu
root="$HOME/build/milog"
rm -rf "$root/source.previous"
if [ -d "$root/source" ]; then
  mv "$root/source" "$root/source.previous"
fi
mv "$root/source.next" "$root/source"
rm -rf "$root/source.previous"
mkdir -p "$root/source/build"'
gt "${host}" "${remote_activate}"

version="${VERSION:-dev}"
source_date_epoch="${SOURCE_DATE_EPOCH:-0}"
printf -v quoted_version '%q' "${version}"
printf -v quoted_epoch '%q' "${source_date_epoch}"

remote_prefix="set -eu
cd \"\$HOME/build/milog/source\"
export HOST_UID=\$(id -u)
export HOST_GID=\$(id -g)
export VERSION=${quoted_version}
export SOURCE_DATE_EPOCH=${quoted_epoch}"

case "${target}" in
  image)
    remote_action="docker compose build runtime"
    ;;
  all)
    remote_action="docker compose run --rm test
docker compose run --rm coverage
docker compose run --rm race
docker compose run --rm vuln
docker compose run --rm debug
docker compose run --rm release
docker compose build runtime"
    ;;
  *)
    remote_action="docker compose run --rm ${target}"
    ;;
esac

gt "${host}" "${remote_prefix}
${remote_action}"

if [[ "${target}" == "format" ]]; then
  gt "${host}" 'cd "$HOME/build/milog/source" && find . -type f -name "*.go" -not -path "./build/*" -print0 | tar --null -T - -czf -' \
    | tar -xzf - -C "${project_root}"
fi

if [[ "${target}" == "debug" || "${target}" == "release" || "${target}" == "coverage" || "${target}" == "all" ]]; then
  mkdir -p "${project_root}/build"
  artifact_target="${target}"
  if [[ "${target}" == "all" ]]; then
    artifact_target="debug release coverage"
  fi
  gt "${host}" "tar -C \"\$HOME/build/milog/source/build\" -czf - ${artifact_target}" \
    | tar -xzf - -C "${project_root}/build"
fi
