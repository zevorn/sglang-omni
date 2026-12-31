#!/usr/bin/env bash
set -euo pipefail

# Personal maintenance workflow for Voxt on personal/voxt-main:
# rebase onto upstream/main (or a release tag), verify, rebuild, and install /Applications/Voxt.app.

TARGET="upstream/main"
SKIP_REBASE=0
REBUILD_NATIVE=0
APPLY_SETTINGS=0
RESET_TCC=0
PUSH_ORIGIN=0

usage() {
  cat <<'EOF'
Usage: Voxt/scripts/update-personal.sh [options]

Options:
  --target <ref>     Upstream ref or tag to rebase onto (default: upstream/main)
  --skip-rebase      Skip git fetch and git rebase; test, build, and install only
  --rebuild-native   Force rebuild of helper, omni, voiceprint_encoder, and tinyasr_server
  --apply-settings   Apply personal Typeless theme and App Enhancement rules to voxtnew.db
  --reset-tcc        Reset stale ad-hoc Accessibility/Microphone TCC records and open Settings
  --push             Push rebased personal/voxt-main to origin with --force-with-lease
  -h, --help         Show this help
EOF
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --target)
      TARGET="${2:?missing ref after --target}"
      shift 2
      ;;
    --skip-rebase)
      SKIP_REBASE=1
      shift
      ;;
    --rebuild-native)
      REBUILD_NATIVE=1
      shift
      ;;
    --apply-settings)
      APPLY_SETTINGS=1
      shift
      ;;
    --reset-tcc)
      RESET_TCC=1
      shift
      ;;
    --push)
      PUSH_ORIGIN=1
      shift
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      echo "Unknown option: $1" >&2
      usage >&2
      exit 2
      ;;
  esac
done

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
VOXT_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"
REPO_DIR="$(cd "$VOXT_DIR/.." && pwd)"

cd "$REPO_DIR"
BRANCH="$(git branch --show-current)"
if [[ "$BRANCH" != "personal/voxt-main" ]]; then
  echo "Expected branch personal/voxt-main, got: ${BRANCH:-detached}" >&2
  exit 1
fi

if [[ "$SKIP_REBASE" -eq 0 ]]; then
  if [[ -n "$(git status --porcelain)" ]]; then
    echo "Working tree is not clean. Commit or stash changes before rebasing." >&2
    exit 1
  fi
  echo "==> Fetching upstream refs and tags..."
  git fetch upstream --tags
  echo "==> Rebasing personal/voxt-main onto $TARGET..."
  git rebase "$TARGET"
fi

cd "$VOXT_DIR"

OMNI_BIN="$VOXT_DIR/resources/darwin-arm64/omni/bin"
HELPER_BIN="$VOXT_DIR/resources/darwin-arm64/helper/voxtnew-helper"

if [[ "$REBUILD_NATIVE" -eq 1 || ! -x "$HELPER_BIN" ]]; then
  echo "==> Building macOS helper..."
  "$SCRIPT_DIR/build-helper.sh"
fi
if [[ "$REBUILD_NATIVE" -eq 1 || ! -x "$OMNI_BIN/qwen3_asr_server" ]]; then
  echo "==> Building MLX omni speech servers..."
  "$SCRIPT_DIR/build-omni.sh"
fi
if [[ "$REBUILD_NATIVE" -eq 1 || ! -x "$OMNI_BIN/voiceprint_encoder" ]]; then
  echo "==> Building CPU ASR and voiceprint_encoder..."
  "$SCRIPT_DIR/build-cpu-asr.sh"
fi
if [[ "$REBUILD_NATIVE" -eq 1 || ! -x "$OMNI_BIN/tinyasr_server" ]]; then
  echo "==> Building tinyasr_server..."
  "$SCRIPT_DIR/build-tinyasr.sh"
fi

echo "==> Running verification tests..."
go test ./internal/models/... ./internal/settings/... ./internal/voiceprint/... ./internal/learn/...
go test ./internal/omni -run 'TestTinyASR'
go test ./internal/session -run 'TestVoiceprint'
go test ./app -run 'TestTypeless|TestVoiceprint|TestTinyASR|TestOverlay|TestAppearance|TestLearn'

echo "==> Building Voxt.app..."
go tool mygo build

echo "==> Installing /Applications/Voxt.app..."
pkill -x Voxt || true
sleep 1
rm -rf /Applications/Voxt.app
ditto "$VOXT_DIR/build/darwin-arm64/Voxt.app" /Applications/Voxt.app

if [[ "$APPLY_SETTINGS" -eq 1 ]]; then
  echo "==> Applying personal settings and App Enhancement rules..."
  python3 "$SCRIPT_DIR/apply-personal-settings.py"
fi

if [[ -f "$HOME/Library/Application Support/VoxtNew/personal-models/qwen3-asr-1.7b-personal-8bit/model.safetensors" ]]; then
  echo "==> Ensuring personal Qwen3-ASR 1.7B weights are active..."
  "$SCRIPT_DIR/switch-personal-asr.sh" personal
fi

if [[ "$RESET_TCC" -eq 1 ]]; then
  echo "==> Resetting stale ad-hoc TCC entries for dev.hehehai.voxtnew..."
  tccutil reset Accessibility dev.hehehai.voxtnew || true
  tccutil reset Microphone dev.hehehai.voxtnew || true
fi

echo "==> Launching /Applications/Voxt.app..."
open /Applications/Voxt.app

if [[ "$RESET_TCC" -eq 1 ]]; then
  open "x-apple.systempreferences:com.apple.preference.security?Privacy_Accessibility"
fi

if [[ "$PUSH_ORIGIN" -eq 1 ]]; then
  echo "==> Pushing personal/voxt-main to origin..."
  cd "$REPO_DIR"
  git push --force-with-lease origin personal/voxt-main
fi

echo "==> Done."
