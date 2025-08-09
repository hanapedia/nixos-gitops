#!/usr/bin/env bash
set -euo pipefail

# Trigger immediate sync via HTTP POST
curl -X POST -s -o /dev/null -w "%{http_code}\n" \
    http://127.0.0.1:8080/sync
