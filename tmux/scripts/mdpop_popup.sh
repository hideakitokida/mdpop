#!/usr/bin/env bash
# mdpop popup launcher script.
#
# This script is invoked when the tmux key binding (prefix + @mdpop-key) is
# pressed. It delegates to the 'mdpop popup' subcommand, which handles:
#   - Clipboard file-path detection (PBI-6)
#   - Interactive file selection UI if no path is available (PBI-7)
#   - tmux display-popup launch with 80% size centered overlay (PBI-4)
#
# Requirements:
#   - mdpop binary must be available in $PATH
#   - Must be executed from within an active tmux session

mdpop popup
