#!/usr/bin/env bash
set -euo pipefail

grep -E '^(\.github/|infra/|backend/migraciones/)' || true
