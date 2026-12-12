#!/usr/bin/env bash
# 从本模板生成一个新工程：改名、改 Bundle ID、改写 Go module、生成三端图标。
# 用法：scripts/bootstrap.sh <AppName> <bundle.id> [选项]
# 示例：scripts/bootstrap.sh Acme com.acme.app --dry-run
#      scripts/bootstrap.sh Acme com.acme.app --domain acme.com --icon assets/logo/app.png --yes

set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

if ! command -v python3 >/dev/null 2>&1; then
  echo "需要 python3（用于改名与图标生成）" >&2
  exit 69
fi

exec python3 "$ROOT/scripts/bootstrap.py" "$@"
