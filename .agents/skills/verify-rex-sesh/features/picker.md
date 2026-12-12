# Native picker

## Sub-features

The native picker renders sessions, marks the caller's session with ◆, shows agent status and moves the selection in response to keys.

## How to get to it (user POV)

Run `rex-sesh picker`, invoke **Sesh: Pick Session** in the palette, or use the installed binding (commonly `ctrl+a s`). The CLI action below exercises the installed layer with focus disabled. Palette and binding need separate observations. The optional `picker --fzf` has its own interface.

## Driving it with Rex

After doctor and the fixture run, open over your own tab. Record commands, and issue each next key only after inspecting its preceding frame.

```sh
rex --autostart=false do -s "$REX_BLOCK" -b "$REX_BLOCK" sesh_picker focus=false --json > "$EVIDENCE/open.json"
B=$(jq -er '.block_ids[0] | select(type == "string" and startswith("block:"))' "$EVIDENCE/open.json")
rex --autostart=false capture -b "$B" --trim > "$EVIDENCE/initial.txt"
rex --autostart=false send-key -b "$B" ctrl+j
rex --autostart=false capture -b "$B" --trim > "$EVIDENCE/focused.txt"
# Once focus is on the list, move from row one to row two.
rex --autostart=false send-key -b "$B" ctrl+j
rex --autostart=false capture -b "$B" --trim > "$EVIDENCE/moved.txt"
```

Wait for the launch animation to finish and the list and footer to appear before moving. Require at least two rows. The first Ctrl+J focuses the list. Compare the selection counter after the second press. Allow time for redraw and recapture as needed. Compare the rail before and after movement. Move off the calling session to see its ◆. Compare status with the agent actually running there. Working animates, done uses ●, and an idle session need not show activity. If the fixture lacks the relevant agent state, record the gap. Run the [preview check](previews.md), then Esc, including on an assertion failure.

```sh
rex --autostart=false send-key -b "$B" esc
rex --autostart=false capture -b "$B" --trim
```

The final capture must fail with a missing target for that exact block. A connection error leaves cleanup unverified.

## Isolated close

Run [close.sh](../SKILL.md#drive) against the checkout. F2 opens settings with the default configuration. Esc returns to the picker without saving. With a custom config check the footer for the configured settings key or click **settings**.

Check `protected.txt` for the refusal to close the session running the picker. Ctrl+X only works on open Rex sessions after discovery finishes. In `cancel.txt` and `confirm.txt` compare the full ID with the second of the two same-name sessions in `before.json`. The ID has its own line even when the title is truncated. Esc cancels the first prompt. Only the private harness sends y to the second prompt, stopping that session's programs. Require both IDs after cancellation, only the other duplicate and the picker in `after.json`, the same filter in `refreshed.txt`, and zero in `picker.exit` after Esc.

## Gotchas

The selection rail can cover ◆. A focused palette or binding launch can move keyboard focus. Reserve it for a user-driven check. Apply the live-switch restriction in [SKILL.md](../SKILL.md#drive) to every entry point.
