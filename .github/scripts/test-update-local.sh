#!/usr/bin/env bash
# Run via just test-update, which builds bin/rex-sesh. Requires jq and Rex.
set -euo pipefail
fixture=$(mktemp -d)
trap 'rm -rf "$fixture"' EXIT
# Resolve mise shims while the real home and its tool installs are visible.
for tool in jq rex; do
    case "$(command -v "$tool" || true)" in
        */shims/*) resolved=$(mise which "$tool"); export PATH="$(dirname "$resolved"):$PATH" ;;
    esac
done
stub=false
if [[ "${1:-}" == --stub ]] || ! command -v rex >/dev/null; then
    stub=true
    echo "Testing installer file handling with a Rex fixture"
    mkdir "$fixture/tools"
    cat > "$fixture/tools/rex" <<'STUB'
#!/usr/bin/env bash
set -eu
[[ "$1 $2" == "config check" ]]
if [[ "${3:-}" == --json ]]; then
    case "${REX_FIXTURE_RESULT:-installed}" in
        missing)
            if ! grep -Fq 'require("sesh")' "$4"; then echo '{"actions":[]}'; exit 0; fi
            source=sesh.lua ;;
        reject) exit 1 ;;
        foreign) source=plugins/sesh.lua ;;
        installed) source=sesh.lua ;;
    esac
    printf '{"actions":[{"name":"sesh_picker","source":"%s:1"},{"name":"sesh_last","source":"%s:2"}]}\n' "$source" "$source"
fi
STUB
    chmod +x "$fixture/tools/rex"
    export PATH="$fixture/tools:$PATH"
fi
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
export REX_FIXTURE_RESULT=reject
if update; then exit 1; fi
cmp "$REX_CONFIG" "$fixture/original-init"
test ! -e "$module"
binary="$HOME/.local/bin/rex-sesh"
test ! -e "$binary"
printf 'previous executable\n' > "$binary"
chmod 755 "$binary"
cp "$binary" "$fixture/old-binary"
printf '%s\n' '-- Custom bindings for a rex.action supplied by the module' "rex.bind('ctrl+a>s', 'sesh_picker')" > "$module"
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

export REX_FIXTURE_RESULT=missing
# Test a successful migration and an identical second install.
printf 'require("other")\n' > "$REX_CONFIG"
touch "$config/other.lua"
update
test ! -e "$XDG_CONFIG_HOME/rex"
cmp bin/rex-sesh "$HOME/.local/bin/rex-sesh"
grep -Fx "rex.bind('ctrl+a>s', 'sesh_picker')" "$module"
cp "$module" "$fixture/installed-module"
printf 'require("other")\n\nrequire("sesh")\n' > "$fixture/installed-init"
cmp "$REX_CONFIG" "$fixture/installed-init"
backups=("$module".backup.*)
cmp "$fixture/original-module" "${backups[0]}"
update
cmp "$REX_CONFIG" "$fixture/installed-init"
cmp "$module" "$fixture/installed-module"
after=("$module".backup.*)
test "${#backups[@]}" -eq "${#after[@]}"
rex config check "$REX_CONFIG"
tail -n "$(wc -l < "$fixture/original-module")" "$module" | cmp - "$fixture/original-module"
unset REX_FIXTURE_RESULT
for statement in 'local sesh = require("sesh")' 'pcall(require, "sesh")'; do
    printf '%s\n' "$statement" > "$REX_CONFIG"
    cp "$REX_CONFIG" "$fixture/expected"
    update
    cmp "$REX_CONFIG" "$fixture/expected"
done

# Upgrade a module from before the shared lua/rex-sesh/init.lua, which defined
# its actions at the top level: first one from before the generator marked
# its bindings section, then one with the marker.
legacy() {
    cat <<'LUA'
-- rex-sesh: a Sesh-style session picker for Rex.
local bin = "/old/rex-sesh"
rex.action{
  name = "sesh_picker",
  run = function() end,
}
rex.action{
  name = "sesh_last",
  run = function() end,
}
LUA
}
for marker in '' '-- User bindings'; do
    {
        legacy
        if [[ -n "$marker" ]]; then echo "$marker"; fi
        echo 'rex.bind("ctrl+a>l", "sesh_last")'
        cat "$fixture/original-module"
    } > "$module"
    update
    grep -Fx 'local sesh = (function()' "$module"
    if grep -Fq '/old/rex-sesh' "$module"; then exit 1; fi
    test "$(grep -Fxc -- '-- User bindings' "$module")" -eq 1
    grep -Fx 'rex.bind("ctrl+a>l", "sesh_last")' "$module"
    tail -n "$(wc -l < "$fixture/original-module")" "$module" | cmp - "$fixture/original-module"
done

# A current module without its marker has no safe place to split.
cp "$module" "$fixture/marked"
sed '/^-- User bindings$/d' "$fixture/marked" > "$module"
cp "$module" "$fixture/unmarked"
if update; then exit 1; fi
cmp "$module" "$fixture/unmarked"
cp "$fixture/marked" "$module"
update
cmp "$module" "$fixture/marked"

# A binding above the marker would be lost with the regenerated part.
for line in 'rex.bind("ctrl+x", "sesh_picker")' '  key = "ctrl+x",'; do
    awk -v line="$line" '
        /^-- User bindings$/ && line !~ /key =/ { print line }
        { print }
        /^sesh[.]setup[(][{]$/ && line ~ /key =/ { print line }
    ' "$fixture/marked" > "$module"
    grep -Fxq -- "$line" "$module"
    cp "$module" "$fixture/edited"
    if update; then exit 1; fi
    cmp "$module" "$fixture/edited"
done
# So would a key that shares a line with another setup option.
sed 's/^  bin = \(.*\),$/  bin = \1, last_key = "ctrl+x",/' "$fixture/marked" > "$module"
grep -q '^  bin = .*, last_key = "ctrl+x",$' "$module"
cp "$module" "$fixture/edited"
if update; then exit 1; fi
cmp "$module" "$fixture/edited"
cp "$fixture/marked" "$module"

# A broken new executable fails before Lua validation and restores the old copy.
installer="$PWD/.github/scripts/update-local.sh"
mkdir -p "$fixture/broken/bin"
printf '#!/bin/sh\nexit 1\n' > "$fixture/broken/bin/rex-sesh"
if (cd "$fixture/broken" && bash "$installer"); then exit 1; fi
cmp bin/rex-sesh "$binary"

# Reject a module with action definitions but no recognizable generator header.
sed '1d' "$fixture/installed-module" > "$module"
cp "$module" "$fixture/hand-edited"
if update; then exit 1; fi
cmp "$module" "$fixture/hand-edited"

# Identical action names registered from a nested module belong to that module.
cp "$fixture/installed-module" "$module"
mkdir "$config/plugins"
cp "$module" "$config/plugins/sesh.lua"
printf 'require("plugins.sesh")\n' > "$REX_CONFIG"
cp "$REX_CONFIG" "$fixture/expected"
if REX_FIXTURE_RESULT=foreign update; then exit 1; fi
cmp "$REX_CONFIG" "$fixture/expected"
cmp "$module" "$fixture/installed-module"

if ! "$stub"; then
    cp "$module" "$fixture/before-override"
    cat >> "$module" <<'LUA'
local r = rex
r.action{ name = "sesh_picker", title = "Existing picker", run = function() end }
LUA
    cp "$module" "$fixture/with-override"
    printf 'require("sesh")\n' > "$REX_CONFIG"
    if update; then exit 1; fi
    cmp "$module" "$fixture/with-override"
    cp "$fixture/before-override" "$module"

    # A syntactically valid candidate can still skip the appended import.
    printf 'if true then return end\n' > "$REX_CONFIG"
    cp "$REX_CONFIG" "$fixture/expected"
    if update; then exit 1; fi
    cmp "$REX_CONFIG" "$fixture/expected"
fi

# A failed rename must preserve the linked init and its contents.
mv "$REX_CONFIG" "$fixture/linked-init"
ln -s "$fixture/linked-init" "$REX_CONFIG"
printf '%s\n' '-- original init' > "$fixture/linked-init"
cp "$REX_CONFIG" "$fixture/expected"
mkdir "$fixture/fail-rename"
export REAL_MV
REAL_MV=$(command -v mv)
cat > "$fixture/fail-rename/mv" <<'STUB'
#!/usr/bin/env bash
if [[ "${!#}" == "$FAIL_TARGET" ]]; then exit 1; fi
exec "$REAL_MV" "$@"
STUB
chmod +x "$fixture/fail-rename/mv"
if PATH="$fixture/fail-rename:$PATH" FAIL_TARGET="$(realpath "$REX_CONFIG")" REX_FIXTURE_RESULT=missing update; then exit 1; fi
test -L "$REX_CONFIG"
cmp "$REX_CONFIG" "$fixture/expected"
