# Command and pane previews

## Sub-features

Local rows show a directory or session summary. Host rows show remote session metadata. Pane mode reads the visible screen of the selected session.

## How to get to it (user POV)

Open the native picker, highlight a row and use the configured preview toggle (default Ctrl+O).

## Driving it with Rex

From the [open picker](picker.md), highlight a Rex row with a JSON `block_id`. If it starts in PANE, toggle to PREVIEW first. Capture its name and PREVIEW contents. For a host row check the host, session ID and path against its JSON row. Toggle and capture:

```sh
rex --autostart=false send-key -b "$B" ctrl+o
# Wait for PANE and a refresh before retaining the frame.
rex --autostart=false capture -b "$B" --trim > "$EVIDENCE/toggled.txt"
```

Recapture until the selected name and content settle. Compare a recognizable line with a read-only capture of that row's JSON `block_id` on its server (`rex --autostart=false -S "$HOST" capture -b "$ROW_BLOCK" --trim` for a host). Toggle back and confirm PREVIEW returns. Highlight a directory in pane mode and confirm it keeps its directory preview. Finish the picker cleanup.

## Gotchas

A missing session view or block ID can leave pane mode without a screen to read. A hidden preview or a remapped key affects this check. Narrow layouts can stack the panes. Screen contents can change each second. Record only private evidence suitable for the selected pane.
