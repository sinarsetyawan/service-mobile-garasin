#!/usr/bin/env bash
# Start service Go (production) di background
set -e
cd "$(dirname "$0")"

BIN=./mitra-bengkel
PID_FILE=app.pid
LOG_FILE=app.log

if [ ! -x "$BIN" ]; then
  echo "!! Binary belum ada. Jalankan ./build.sh dulu."
  exit 1
fi

if [ -f "$PID_FILE" ] && kill -0 "$(cat "$PID_FILE")" 2>/dev/null; then
  echo "!! Sudah berjalan (PID $(cat "$PID_FILE")). Jalankan ./stop.sh dulu."
  exit 1
fi

echo ">> Start service Go (production)..."
# .env dibaca sendiri oleh aplikasi (godotenv) dari direktori ini
nohup "$BIN" > "$LOG_FILE" 2>&1 &
echo $! > "$PID_FILE"
echo ">> Berjalan dengan PID $(cat "$PID_FILE"). Log: tail -f $LOG_FILE"
