#!/usr/bin/env bash
# Test failure paths without connecting to a database.
set -euo pipefail
work=$(mktemp -d)
trap 'find "$work" -depth -delete' EXIT
cd "$(dirname "$0")"
mkdir "$work/bin"
cat > "$work/bin/pg_dumpall" <<'MOCK'
#!/usr/bin/env bash
echo '-- PostgreSQL database cluster dump'
case "$DUMP_CASE" in
  error) exit 7 ;;
  truncated) exit 0 ;;
  complete) echo '-- PostgreSQL database cluster dump complete' ;;
esac
MOCK
chmod +x "$work/bin/pg_dumpall"
export PATH="$work/bin:$PATH"
for failure in error truncated; do
  if DUMP_CASE=$failure bash backup-postgres.sh "$work/output"; then
    echo "Unexpected success for $failure" >&2
    exit 1
  fi
  test -z "$(find "$work/output" -type f)"
done
cat > "$work/bin/gzip" <<'MOCK'
#!/usr/bin/env bash
# Simulate an interrupted disk write.
printf partial
exit 1
MOCK
chmod +x "$work/bin/gzip"
if DUMP_CASE=complete bash backup-postgres.sh "$work/output"; then
  echo "Unexpected success after a write failure" >&2
  exit 1
fi
test -z "$(find "$work/output" -type f)"
rm "$work/bin/gzip"
DUMP_CASE=complete bash backup-postgres.sh "$work/output"
test "$(find "$work/output" -type f | wc -l)" -eq 1
gzip -t "$work"/output/*.sql.gz
