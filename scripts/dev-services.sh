#!/usr/bin/env bash
# Jalankan auth-service dan user-service dengan air di jendela terminal terpisah.
# Pakai dari repo root: bash scripts/dev-services.sh
# Di Windows (Git Bash): bisa buka 2 jendela Git Bash baru.

set -e
REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
AUTH_DIR="$REPO_ROOT/services/auth-service"
USER_DIR="$REPO_ROOT/services/user-service"

if ! command -v air &>/dev/null; then
  echo "Air tidak ditemukan. Pastikan \$HOME/go/bin ada di PATH (cek ~/.bash_profile)."
  echo "Install: go install github.com/air-verse/air@latest"
  exit 1
fi

[ -d "$AUTH_DIR" ] || { echo "Folder tidak ada: $AUTH_DIR"; exit 1; }
[ -d "$USER_DIR" ] || { echo "Folder tidak ada: $USER_DIR"; exit 1; }

echo "Membuka jendela untuk auth-service (8081) dan user-service (8082)..."

# Windows (Git Bash): buka jendela Git Bash baru
if [[ "$OSTYPE" == "msys" || "$OSTYPE" == "cygwin" ]]; then
  AUTH_UNIX=$(cygpath -u "$AUTH_DIR" 2>/dev/null || echo "$AUTH_DIR")
  USER_UNIX=$(cygpath -u "$USER_DIR" 2>/dev/null || echo "$USER_DIR")
  # start = cmd's start; buka jendela bash baru
  if command -v start &>/dev/null; then
    start "Auth (air)" bash -c "cd '$AUTH_UNIX' && air; exec bash"
    start "User (air)" bash -c "cd '$USER_UNIX' && air; exec bash"
    echo "Dua jendela terminal sudah dibuka."
    exit 0
  fi
fi

# Linux/macOS: gunakan terminal yang ada (gnome-terminal, xterm, osascript)
if command -v gnome-terminal &>/dev/null; then
  gnome-terminal -- bash -c "cd '$AUTH_DIR' && echo 'auth-service' && air; exec bash"
  gnome-terminal -- bash -c "cd '$USER_DIR' && echo 'user-service' && air; exec bash"
  echo "Dua jendela terminal sudah dibuka."
  exit 0
fi
if command -v xterm &>/dev/null; then
  xterm -e "cd '$AUTH_DIR' && air; exec bash" &
  xterm -e "cd '$USER_DIR' && air; exec bash" &
  echo "Dua jendela xterm sudah dibuka."
  exit 0
fi

# Fallback: jalankan di background di terminal ini (output tercampur)
echo "Tip: Jalankan dari VS Code: Task 'Dev: semua service (air)' untuk terminal terpisah di IDE."
echo "Menjalankan auth-service di background..."
(cd "$AUTH_DIR" && air) &
AUTH_PID=$!
echo "Menjalankan user-service di background..."
(cd "$USER_DIR" && air) &
USER_PID=$!
echo "auth-service PID: $AUTH_PID, user-service PID: $USER_PID"
echo "Ctrl+C untuk hentikan keduanya."
trap "kill $AUTH_PID $USER_PID 2>/dev/null; exit" INT TERM
wait
