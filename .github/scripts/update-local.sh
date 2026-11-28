#!/usr/bin/env bash
set -euo pipefail

binary="$HOME/.local/bin/rex-sesh"
init="${REX_CONFIG:-${XDG_CONFIG_HOME:-$HOME/.config}/rex/init.lua}"
config=$(dirname "$init")
module="$config/sesh.lua"
mkdir -p "$(dirname "$binary")" "$config"
if [[ "$init" -ef "$module" || "$(basename "$init")" == sesh.lua ]]; then
    echo "Rex's init file and picker module must be different files: $init" >&2
    exit 1
fi

command -v jq >/dev/null || { echo "just update requires jq" >&2; exit 1; }
work=$(mktemp -d "$config/.rex-sesh-update.XXXXXX")
binary_work=''
restore_binary=false
restore_module=false
backup=''
candidate=''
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
if [[ -f "$module" ]]; then
    # The generator ends its action definitions before user bindings. Keep the
    # entire suffix, including multiline calls, arguments, and helper variables.
    awk '
        NR == 1 { generated = /^-- rex-sesh: a Sesh-style session picker for Rex\.$/ }
        suffix == 1 && /^-- User bindings$/ { suffix = 2; next }
        !generated || suffix { print; next }
        /^  name = "sesh_last",$/ { last_action = 1 }
        last_action && /^}$/ { suffix = 1; next }
        /rex[.]bind[[:space:]]*[(]/ { ambiguous = 1 }
        END { if (generated && (!suffix || ambiguous)) exit 1 }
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
rex config check --json "$candidate" > "$work/config.json"
if ! jq -e '[.actions[]?.name] | index("sesh_picker") and index("sesh_last")' "$work/config.json" >/dev/null; then
    printf '\nrequire("sesh")\n' >> "$candidate"
fi
rex config check "$candidate"
if ! cmp -s "$candidate" "$init"; then
    cat "$candidate" > "$init"
fi
restore_module=false
restore_binary=false
echo "Installed $binary. Run rex config reload to activate the module."
