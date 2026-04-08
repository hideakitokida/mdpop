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
