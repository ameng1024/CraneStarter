#!/usr/bin/env bash
# Runs on the database host. Publish only a complete, readable dump.
set -euo pipefail
umask 077
directory="${1:?backup directory required}"
mkdir -p "$directory"
tmp=$(mktemp "$directory/.pre-deploy-XXXXXXXX")
trap 'rm -- "$tmp"' EXIT
pg_dumpall -h 127.0.0.1 -p 5433 -U postgres | gzip -c > "$tmp"
gzip -t "$tmp"
gzip -dc "$tmp" | awk '/^-- PostgreSQL database cluster dump complete/ {done=1} END {exit !done}'
target="$directory/pre-deploy-$(date +%Y%m%d-%H%M%S)-${tmp##*-}.sql.gz"
mv "$tmp" "$target"
trap - EXIT
printf 'Backup complete %s\n' "$target"
