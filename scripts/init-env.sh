#!/usr/bin/env bash
# Writes .env with freshly generated secrets. It never overwrites an existing file.
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
target="$root/.env"

if [ -e "$target" ]; then
  echo "$target already exists, leaving it alone" >&2
  exit 1
fi
command -v openssl >/dev/null || { echo "openssl is required" >&2; exit 1; }

umask 077
jwt="$(openssl rand -hex 32)"
access="$(openssl rand -hex 16)"
secret="$(openssl rand -hex 32)"

awk -v jwt="$jwt" -v access="$access" -v secret="$secret" '
  /^JWT_SECRET=/    { print "JWT_SECRET=" jwt; next }
  /^S3_ACCESS_KEY=/ { print "S3_ACCESS_KEY=" access; next }
  /^S3_SECRET_KEY=/ { print "S3_SECRET_KEY=" secret; next }
  { print }
' "$root/.env.example" > "$target"

echo "wrote $target with new secrets"
