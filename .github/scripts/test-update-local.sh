#!/usr/bin/env bash
# Run via just test-update, which builds bin/rex-sesh. Requires jq and Rex.
set -euo pipefail
if ! command -v rex >/dev/null; then
    echo "Skipping installer test: Rex CLI unavailable"
    exit 0
fi
fixture=$(mktemp -d)
trap 'rm -rf "$fixture"' EXIT
export HOME="$fixture/home" XDG_CONFIG_HOME="$fixture/unused"
config="$fixture/custom config"
export REX_CONFIG="$config/profile.lua"
mkdir -p "$config"
module="$config/sesh.lua"
update() { bash .github/scripts/update-local.sh; }

# A previously valid init must survive a rejected edit, with or without a module.
printf 'return {}\n' > "$REX_CONFIG"
cp "$REX_CONFIG" "$fixture/original-init"
rex config check "$REX_CONFIG"
if update; then exit 1; fi
cmp "$REX_CONFIG" "$fixture/original-init"
test ! -e "$module"
binary="$HOME/.local/bin/rex-sesh"
test ! -e "$binary"
printf 'previous executable\n' > "$binary"
chmod 755 "$binary"
cp "$binary" "$fixture/old-binary"
printf '%s\n' '-- custom action configuration' "rex.bind('ctrl+a>s', 'sesh_picker')" > "$module"
cat >> "$module" <<'LUA'
local shortcut = "ctrl+a>p"
rex.bind(
    shortcut,
    "sesh_picker",
    { args = { focus = false } }
)
LUA
cp "$module" "$fixture/original-module"
if update; then exit 1; fi
cmp "$binary" "$fixture/old-binary"
test -x "$binary"
cmp "$module" "$fixture/original-module"
cmp "$REX_CONFIG" "$fixture/original-init"

# Test a successful migration and an identical second install.
printf 'require("other")\n' > "$REX_CONFIG"
touch "$config/other.lua"
update
test ! -e "$XDG_CONFIG_HOME/rex"
cmp bin/rex-sesh "$HOME/.local/bin/rex-sesh"
grep -Fx "rex.bind('ctrl+a>s', 'sesh_picker')" "$module"
cp "$module" "$fixture/installed-module"
cp "$REX_CONFIG" "$fixture/installed-init"
backups=("$module".backup.*)
cmp "$fixture/original-module" "${backups[0]}"
update
cmp "$REX_CONFIG" "$fixture/installed-init"
cmp "$module" "$fixture/installed-module"
after=("$module".backup.*)
test "${#backups[@]}" -eq "${#after[@]}"
rex config check "$REX_CONFIG"
tail -n "$(wc -l < "$fixture/original-module")" "$module" | cmp - "$fixture/original-module"
for statement in 'local sesh = require("sesh")' 'pcall(require, "sesh")'; do
    printf '%s\n' "$statement" > "$REX_CONFIG"
    cp "$REX_CONFIG" "$fixture/expected"
    update
    cmp "$REX_CONFIG" "$fixture/expected"
done

# Upgrade a module from before the generator marked its bindings section.
"$binary" lua --last-key 'ctrl+a>l' | sed '/^-- User bindings$/d' > "$module"
cat "$fixture/original-module" >> "$module"
update
grep -Fx 'rex.bind("ctrl+a>l", "sesh_last")' "$module"
tail -n "$(wc -l < "$fixture/original-module")" "$module" | cmp - "$fixture/original-module"

# A broken new executable fails before Lua validation and restores the old copy.
installer="$PWD/.github/scripts/update-local.sh"
mkdir -p "$fixture/broken/bin"
printf '#!/bin/sh\nexit 1\n' > "$fixture/broken/bin/rex-sesh"
if (cd "$fixture/broken" && bash "$installer"); then exit 1; fi
cmp bin/rex-sesh "$binary"
