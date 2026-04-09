#!/usr/bin/env bash
# mdpop TPM plugin entrypoint.
#
# This script is automatically executed by TPM (tmux Plugin Manager) when
# the plugin is installed or reloaded. It reads the @mdpop-key option from
# tmux and registers the key binding.
#
# Usage (in .tmux.conf):
#   set -g @plugin 'user/mdpop'
#   set -g @mdpop-key 'm'   # optional: default is 'm'
#   run '~/.tmux/plugins/tpm/tpm'

CURRENT_DIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )" && pwd )"

# Read the @mdpop-key option from tmux global options.
# -g : global option
# -q : suppress errors if the option is not set
# -v : output value only (not the option name)
MDPOP_KEY=$(tmux show-option -gqv "@mdpop-key")

# Fall back to 'm' when the option is not set or is empty.
if [ -z "$MDPOP_KEY" ]; then
    MDPOP_KEY="m"
fi

# Register the key binding: prefix + <key> runs the popup script.
tmux bind-key "$MDPOP_KEY" run-shell "$CURRENT_DIR/scripts/mdpop_popup.sh"

# --- PBI-12: マウスモードとクリップボード自動コピー ---

# マウスモードを有効化（tmuxがマウスイベントを処理する）。
# mdpop アプリ自体はマウスモードを使用しないため、tmuxが通常通りマウスを管理する。
tmux set-option -g mouse on 2>/dev/null || true

# copy-mode でのマウスドラッグ選択をシステムクリップボードへ自動コピーする。
# copy-mode と copy-mode-vi の両方を設定する。
if command -v pbcopy >/dev/null 2>&1; then
    # macOS: pbcopy を使用
    tmux bind -T copy-mode MouseDragEnd1Pane send-keys -X copy-pipe-and-cancel "pbcopy"
    tmux bind -T copy-mode-vi MouseDragEnd1Pane send-keys -X copy-pipe-and-cancel "pbcopy"
elif command -v wl-copy >/dev/null 2>&1; then
    # Linux (Wayland): wl-copy を使用
    tmux bind -T copy-mode MouseDragEnd1Pane send-keys -X copy-pipe-and-cancel "wl-copy"
    tmux bind -T copy-mode-vi MouseDragEnd1Pane send-keys -X copy-pipe-and-cancel "wl-copy"
elif command -v xclip >/dev/null 2>&1; then
    # Linux (X11): xclip を使用
    tmux bind -T copy-mode MouseDragEnd1Pane send-keys -X copy-pipe-and-cancel "xclip -selection clipboard"
    tmux bind -T copy-mode-vi MouseDragEnd1Pane send-keys -X copy-pipe-and-cancel "xclip -selection clipboard"
fi
