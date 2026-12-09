#!/usr/bin/env bash
# Installs the sweep units for the current user: the script path in the service is this checkout's.
set -euo pipefail
src=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
dest=${XDG_CONFIG_HOME:-$HOME/.config}/systemd/user
mkdir -p "$dest" "$HOME/.cache/gvl-bench/gotmp"
sed "s|^ExecStart=.*|ExecStart=$src/vxc-sweep.sh|" "$src/vxc-sweep.service" >"$dest/vxc-sweep.service"
cp "$src/vxc-sweep.timer" "$dest/vxc-sweep.timer"
systemctl --user daemon-reload
systemctl --user enable --now vxc-sweep.timer
systemctl --user list-timers vxc-sweep.timer --no-pager
