#!/bin/bash
set -e
export $(grep -v '^#' .env | xargs)
goose -dir internal/infra/db/migrations postgres "$DATABASE_URL" down
