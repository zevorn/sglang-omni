#!/usr/bin/env bash
set -euo pipefail

# Switch local Qwen3-ASR 1.7B 8-bit weights between the fine-tuned personal model
# and the original Hugging Face snapshot blob without rebuilding /Applications/Voxt.app.

MODEL_ROOT="$HOME/Library/Application Support/SGLang Omni/models/models--mlx-community--Qwen3-ASR-1.7B-8bit"
PERSONAL_WEIGHT="$HOME/Library/Application Support/VoxtNew/personal-models/qwen3-asr-1.7b-personal-8bit/model.safetensors"

find_snapshot() {
  local snap
  snap="$(find "$MODEL_ROOT/snapshots" -mindepth 1 -maxdepth 1 -type d | head -n 1)"
  if [[ -z "$snap" ]]; then
    echo "Qwen3-ASR 1.7B 8-bit snapshot not found under: $MODEL_ROOT/snapshots" >&2
    exit 1
  fi
  printf '%s' "$snap"
}

find_base_blob() {
  local blob
  blob="$(find "$MODEL_ROOT/blobs" -type f -size +1000M | head -n 1)"
  if [[ -z "$blob" ]]; then
    echo "Original base model.safetensors blob not found under: $MODEL_ROOT/blobs" >&2
    exit 1
  fi
  printf '../../blobs/%s' "$(basename "$blob")"
}

MODE="${1:-status}"
SNAP="$(find_snapshot)"
LINK="$SNAP/model.safetensors"

case "$MODE" in
  status)
    TARGET="$(readlink "$LINK" 2>/dev/null || echo "<regular file>")"
    if [[ "$TARGET" == "$PERSONAL_WEIGHT" ]]; then
      echo "active: personal ($TARGET)"
    else
      echo "active: base ($TARGET)"
    fi
    ;;
  personal)
    if [[ ! -f "$PERSONAL_WEIGHT" ]]; then
      echo "Personal model weight not found: $PERSONAL_WEIGHT" >&2
      exit 1
    fi
    ln -sfn "$PERSONAL_WEIGHT" "$LINK"
    echo "Switched Qwen3-ASR 1.7B 8-bit to personal model: $PERSONAL_WEIGHT"
    ;;
  base)
    BLOB_REL="$(find_base_blob)"
    ln -sfn "$BLOB_REL" "$LINK"
    echo "Restored Qwen3-ASR 1.7B 8-bit to base model: $BLOB_REL"
    ;;
  *)
    echo "Usage: $0 [status|personal|base]" >&2
    exit 2
    ;;
esac
