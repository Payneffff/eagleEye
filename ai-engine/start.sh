#!/bin/bash
set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$SCRIPT_DIR"

if [ -f .env ]; then
    export $(grep -v '^#' .env | xargs)
fi

export CUDA_VISIBLE_DEVICES=${CUDA_VISIBLE_DEVICES:-0}
export PYTHONPATH="${SCRIPT_DIR}:${PYTHONPATH}"
export LOG_LEVEL=${LOG_LEVEL:-INFO}

HOST=${HOST:-0.0.0.0}
PORT=${PORT:-8004}
WORKERS=${WORKERS:-1}

echo "=========================================="
echo " EagleEye AI Engine v1.0"
echo " Host: ${HOST}:${PORT}"
echo " Workers: ${WORKERS}"
echo " GPU: ${CUDA_VISIBLE_DEVICES}"
echo " Log Level: ${LOG_LEVEL}"
echo "=========================================="

exec python -m uvicorn app.main:app \
    --host "${HOST}" \
    --port "${PORT}" \
    --workers "${WORKERS}" \
    --loop uvloop \
    --log-level "${LOG_LEVEL,,}"
