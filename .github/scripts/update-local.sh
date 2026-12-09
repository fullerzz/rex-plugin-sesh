#!/usr/bin/env bash
set -euo pipefail

binary="$HOME/.local/bin/rex-sesh"
init="${REX_CONFIG:-${XDG_CONFIG_HOME:-$HOME/.config}/rex/init.lua}"
config=$(dirname "$init")
module="$config/sesh.lua"
if [[ "$init" -ef "$module" || "$(basename "$init")" == sesh.lua ]]; then
    echo "Rex's init file and picker module must be different files: $init" >&2
    exit 1
fi

command -v jq >/dev/null || { echo "just update requires jq" >&2; exit 1; }
mkdir -p "$(dirname "$binary")" "$config"
work=$(mktemp -d "$config/.rex-sesh-update.XXXXXX")
binary_work=''
restore_binary=false
restore_module=false
backup=''
candidate=''
init_stage=''
cleanup() {
    if "$restore_binary"; then
        if [[ -e "$binary_work/previous" || -L "$binary_work/previous" ]]; then
            mv -f "$binary_work/previous" "$binary"
        else
            rm -f "$binary"
        fi
    fi
    if [[ -n "$binary_work" ]]; then rm -rf "$binary_work"; fi
    if "$restore_module"; then
        if [[ -n "$backup" ]]; then
            cat "$backup" > "$module" && rm -f "$backup"
        else
            rm -f "$module"
        fi
    fi
    if [[ -n "$init_stage" ]]; then rm -f "$init_stage"; fi
    if [[ -n "$candidate" ]]; then rm -f "$candidate"; fi
    rm -rf "$work"
}
trap cleanup EXIT
if ! cmp -s bin/rex-sesh "$binary" || [[ ! -x "$binary" ]]; then
    binary_work=$(mktemp -d "$(dirname "$binary")/.rex-sesh-update.XXXXXX")
    install -m 755 bin/rex-sesh "$binary_work/new"
    if [[ -e "$binary" || -L "$binary" ]]; then
        cp -Pp "$binary" "$binary_work/previous"
    fi
    mv -f "$binary_work/new" "$binary"
    restore_binary=true
fi
"$binary" lua > "$work/sesh.lua"
bindings_line=$(awk '/^-- User bindings$/ { print NR; exit }' "$work/sesh.lua")
if [[ -f "$module" ]]; then
    # The generator ends its action definitions before user bindings. Keep the
    # entire suffix, including multiline calls, arguments, and helper variables.
    # A module from before the shared lua/rex-sesh/init.lua defines its actions
    # at the top level, and one older still has no marker: its bindings start
    # after the sesh_last action. A current module wraps the shared module in
    # a function, which calls rex.bind itself, and always has the marker.
    # Outside that function, a binding above the marker would be lost, whether
    # it is a rex.bind call or a key passed to the setup call.
    awk '
        NR == 1 { generated = /^-- rex-sesh: a Sesh-style session picker for Rex\.$/ }
        suffix == 1 && /^-- User bindings$/ { suffix = 2; next }
        !generated && /^[[:space:]]*local[[:space:]]+bin[[:space:]]*=/ { ambiguous = 1 }
        !generated && /^local sesh = [(]function[(][)]$/ { ambiguous = 1 }
        !generated || suffix { print; next }
        /^-- User bindings$/ { suffix = 2; next }
        /^local sesh = [(]function[(][)]$/ { shared = wrapped = 1; next }
        shared && /^end[)][(][)]$/ { shared = 0; next }
        shared { next }
        /^  name = "sesh_last",$/ { last_action = 1 }
        last_action && /^}$/ { suffix = 1; next }
        /rex[.]bind[[:space:]]*[(]/ { ambiguous = 1 }
        wrapped && /(^|[^[:alnum:]_])(key|last_key)[[:space:]]*=/ { ambiguous = 1 }
        END { if (ambiguous || (generated && !suffix)) exit 1 }
    ' "$module" > "$work/bindings" || {
        echo "Cannot safely separate actions from bindings in $module. Original kept." >&2
        exit 1
    }
    sed -n '1,/^-- User bindings$/p' "$work/sesh.lua" > "$work/actions"
    mv "$work/actions" "$work/sesh.lua"
    cat "$work/bindings" >> "$work/sesh.lua"
fi
if ! cmp -s "$work/sesh.lua" "$module"; then
    if [[ -e "$module" ]]; then
        backup=$(mktemp "$module.backup.XXXXXX")
        cp -p "$module" "$backup"
        echo "Replacing $module with the generated module. Original saved at $backup." >&2
    fi
    restore_module=true
    cat "$work/sesh.lua" > "$module"
fi

# Check beside the active init so require() can load its sibling modules.
candidate=$(mktemp "$config/.rex-sesh-init.XXXXXX")
if [[ -f "$init" ]]; then
    cat "$init" > "$candidate"
fi
# Ask Rex which actions the init actually loaded. This also handles indirect
# imports and pcall(require, "sesh") without parsing user Lua as shell text.
loaded_actions() {
    rex config check --json "$candidate" | jq -er --argjson boundary "$bindings_line" '
        [.actions[]? | select(.name == "sesh_picker" or .name == "sesh_last")]
        | if any(.source // "" | test("^sesh[.]lua:[1-9][0-9]*$") | not) then "foreign"
          elif any(.source | split(":")[1] | tonumber >= $boundary) then "overridden"
          elif (map(.name) | index("sesh_picker") and index("sesh_last")) then "installed"
          else "missing" end'
}
loaded=$(loaded_actions)
if [[ "$loaded" == missing ]]; then
    printf '\nrequire("sesh")\n' >> "$candidate"
    loaded=$(loaded_actions)
fi
if [[ "$loaded" != installed ]]; then
    echo "Expected both sesh actions from $module. Check which module $init loads." >&2
    exit 1
fi
if ! cmp -s "$candidate" "$init"; then
    target="$init"
    if [[ -L "$init" ]]; then target=$(realpath "$init"); fi
    init_stage=$(mktemp "$(dirname "$target")/.rex-sesh-commit.XXXXXX")
    if [[ -e "$target" ]]; then cp -p "$target" "$init_stage"; fi
    cat "$candidate" > "$init_stage"
    mv -f "$init_stage" "$target"
fi
restore_module=false
restore_binary=false
echo "Installed $binary. Run rex config reload to activate the module."
