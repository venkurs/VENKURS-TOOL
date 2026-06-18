#!/usr/bin/env bash
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

echo "=== OSINT Dominion — подготовка к GitHub (venkurs) ==="

if ! git rev-parse --git-dir >/dev/null 2>&1; then
  git init -b main
fi

[[ -f .env ]] && echo "⚠  .env найден — в git не попадёт (.gitignore)"

echo "→ тесты Go..."
go test ./...

echo "→ тесты Rust..."
cargo test --workspace

echo "→ docker compose validate..."
docker compose config --quiet

git add -A
echo ""
git status
echo ""
cat <<'EOF'
Готово. Дальше:

  git commit -m "Initial release: OSINT Dominion 0.2.0"
  git remote add origin git@github.com:venkurs/osint-dominion.git
  git push -u origin main

Подробно: docs/GITHUB.md
EOF
