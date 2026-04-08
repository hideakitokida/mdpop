#!/usr/bin/env bash
#
# start.sh — Launch the mdpop development environment in a tmux session.
#
# Usage:
#   ./scripts/start.sh        (from any directory)
#   bash scripts/start.sh
#
# Creates (or attaches to) a tmux session named "scrum-team" with two panes:
#   Left  (larger)    — Claude Code CLI (`claude`)
#   Right (~90 cols)  — Scrum Team Dashboard (Python)
#
# If the session already exists the script simply attaches to it.

SESSION="scrum-team"
PROJECT_ROOT="/mnt/shared/Develoment/sc-test"
DASHBOARD="/mnt/shared/Develoment/claude-scrum-team/dashboard/app.py"

# ── Guard: require tmux ────────────────────────────────────────────────────────
if ! command -v tmux &>/dev/null; then
    echo "Error: tmux is not installed." >&2
    echo "Install it with your package manager, e.g.:" >&2
    echo "  sudo apt install tmux   # Debian/Ubuntu" >&2
    echo "  sudo pacman -S tmux     # Arch/CachyOS" >&2
    echo "  brew install tmux       # macOS" >&2
    exit 1
fi

# ── If already inside the target session, do nothing ──────────────────────────
if [ "${TMUX:-}" != "" ] && [ "$(tmux display-message -p '#S')" = "$SESSION" ]; then
    echo "Already inside the '$SESSION' tmux session."
    exit 0
fi

# ── If the session already exists, just attach and exit ───────────────────────
if tmux has-session -t "$SESSION" 2>/dev/null; then
    echo "Session '$SESSION' already exists — attaching."
    tmux attach-session -t "$SESSION"
    exit 0
fi

# ── Create a new session with the left pane running claude ────────────────────
tmux new-session -d -s "$SESSION" -c "$PROJECT_ROOT" -x "$(tput cols)" -y "$(tput lines)"

# Rename the initial window for clarity
tmux rename-window -t "$SESSION:0" "mdpop"

# Start Claude Code CLI in the left (initial) pane
tmux send-keys -t "$SESSION:0.0" "claude" Enter

# Split vertically: create the right pane with a fixed width of ~90 columns
tmux split-window -t "$SESSION:0.0" -h -l 90 -c "$PROJECT_ROOT"

# Start the dashboard in the right pane
tmux send-keys -t "$SESSION:0.1" "python3 $DASHBOARD" Enter

# Focus the left pane (claude) on attach
tmux select-pane -t "$SESSION:0.0"

# ── Attach to the newly created session ───────────────────────────────────────
tmux attach-session -t "$SESSION"
