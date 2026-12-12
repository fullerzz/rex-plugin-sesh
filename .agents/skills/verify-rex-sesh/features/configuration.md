# Lua action and launcher

## Sub-features

The generator embeds the binary's path, registers the picker and last-session actions and optionally binds each key. Its shell launcher also handles a host with no installed binary.

## How to get to it (user POV)

Use `rex-sesh lua` or `rex-sesh lua --key 'ctrl+a>s'`. Users normally load the module from Rex's init.lua. Baxter can also load `lua/rex-sesh/init.lua` and call `setup` with its selected binary. Verification can load the generated file directly.

## Driving it with the CLI

From the checkout, generate three variants into the private evidence directory:

```sh
./bin/rex-sesh lua > "$EVIDENCE/plain.lua"
./bin/rex-sesh lua --key 'ctrl+a>s' > "$EVIDENCE/keyed.lua"
./bin/rex-sesh lua --key 'ctrl+a>s' --last-key 'ctrl+a>shift+l' > "$EVIDENCE/both.lua"
rex --autostart=false config check "$EVIDENCE/plain.lua"
rex --autostart=false config check "$EVIDENCE/keyed.lua"
rex --autostart=false config check "$EVIDENCE/both.lua"
rex --autostart=false config check
go test -v -count=1 ./internal/app -run '^(TestPickerStart|TestLua|TestLast)'
```

Require two actions (`sesh_picker`, `sesh_last`) in each file and respectively zero, one and two bindings. Inspect the binary path in the generated setup call. `sesh_last` runs `last` to switch directly to the previous open session. Test the history and switch paths with the fake Rex in the Go suite. Never invoke the installed shortcut without explicit live-switch approval. The last config check reads the user's existing config. The focused Go tests execute the actual launcher with disposable paths, covering the local arguments, host fallback without a Mac client ID, and exit 127 with “Sesh cannot start” and installation guidance when both lookups fail.

## Gotchas

The config checker loads Lua locally. The installed server and keymap can differ. Never overwrite or reload the user's config during verification. Missing-binary presentation in a real layer (including its Exited badge) is a separate observation from shell stderr.
