#!/bin/bash
set -e

if [ -z "$1" ]; then
  echo "Usage: ./scripts/migrate-create.sh migration_name"
  exit 1
fi

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"

goose -dir "$PROJECT_ROOT/internal/infra/db/migrations" create "$1" sql
