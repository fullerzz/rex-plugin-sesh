-- rex-sesh: a Sesh-style session picker for Rex.
--
-- Load this file from a Rex config and call setup with the path of this
-- machine's rex-sesh executable:
--
--   dofile("/path/to/lua/rex-sesh/init.lua").setup({
--     bin = "/path/to/rex-sesh",
--     key = "ctrl+a>s",            -- optional: opens the picker
--     last_key = "ctrl+a>shift+l", -- optional: returns to the previous session
--   })
--
-- Baxter loads it from a checkout and passes the path as
-- ctx.tools["rex-sesh"]. `rex-sesh lua` prints this same file with a setup
-- call for the binary that ran it.

local M = {}

-- Whether this config runs on Windows, and so whether bin does.
local config_windows = package.config:sub(1, 1) == "\\"

-- Starts the picker on a host with /bin/sh. $0 is this machine's bin for a
-- local session. A session on another host passes an empty $0 and runs the
-- host's own copy, without the opener, which belongs to this machine's server.
local START = [[
if [ -x "$0" ]; then exec "$0" "$@"; fi
for c in "$HOME/.local/bin/rex-sesh" "$(command -v rex-sesh)"; do
  if [ -n "$c" ] && [ -x "$c" ]; then exec "$c" "$1"; fi
done
printf '%s\n' "Sesh cannot start: rex-sesh is not installed on this machine." \
  "On this machine, rebuild it with: just build" \
  "On another host, install it from your main machine with: just install-host SSH_DESTINATION" >&2
exit 127
]]

-- Starts the picker on another host that runs Windows: the PowerShell script
-- WindowsPicker in internal/launcher/launcher.go, encoded for
-- -EncodedCommand. It runs the host's own rex-sesh.exe from
-- %LOCALAPPDATA%\Programs\rex-sesh or PATH. A test keeps the two in step.
local WINDOWS_START = {
  "powershell.exe", "-NoLogo", "-NoProfile", "-NonInteractive", "-EncodedCommand",
  "JABjAGEAbgBkAGkAZABhAHQAZQBzACAAPQAgAEAAKAApAAoAaQBmACAAKAAkAGUAbgB2ADoATABPAEMAQQBMAEEAUABQAEQAQQBUAEEAKQAgAHsAIAAkAGMAYQBuAGQAaQBkAGEAdABlAHMAIAArAD0AIABKAG8AaQBuAC0AUABhAHQAaAAgACQAZQBuAHYAOgBMAE8AQwBBAEwAQQBQAFAARABBAFQAQQAgACcAUAByAG8AZwByAGEAbQBzAFwAcgBlAHgALQBzAGUAcwBoAFwAcgBlAHgALQBzAGUAcwBoAC4AZQB4AGUAJwAgAH0ACgAkAGYAbwB1AG4AZAAgAD0AIABHAGUAdAAtAEMAbwBtAG0AYQBuAGQAIAByAGUAeAAtAHMAZQBzAGgALgBlAHgAZQAgAC0AQwBvAG0AbQBhAG4AZABUAHkAcABlACAAQQBwAHAAbABpAGMAYQB0AGkAbwBuACAALQBFAHIAcgBvAHIAQQBjAHQAaQBvAG4AIABTAGkAbABlAG4AdABsAHkAQwBvAG4AdABpAG4AdQBlACAAfAAgAFMAZQBsAGUAYwB0AC0ATwBiAGoAZQBjAHQAIAAtAEYAaQByAHMAdAAgADEACgBpAGYAIAAoACQAZgBvAHUAbgBkACkAIAB7ACAAJABjAGEAbgBkAGkAZABhAHQAZQBzACAAKwA9ACAAJABmAG8AdQBuAGQALgBTAG8AdQByAGMAZQAgAH0ACgBmAG8AcgBlAGEAYwBoACAAKAAkAGMAIABpAG4AIAAkAGMAYQBuAGQAaQBkAGEAdABlAHMAKQAgAHsACgAgACAAaQBmACAAKABUAGUAcwB0AC0AUABhAHQAaAAgAC0ATABpAHQAZQByAGEAbABQAGEAdABoACAAJABjACAALQBQAGEAdABoAFQAeQBwAGUAIABMAGUAYQBmACkAIAB7ACAAJgAgACQAYwAgAHAAaQBjAGsAZQByADsAIABlAHgAaQB0ACAAJABMAEEAUwBUAEUAWABJAFQAQwBPAEQARQAgAH0ACgB9AAoAWwBDAG8AbgBzAG8AbABlAF0AOgA6AEUAcgByAG8AcgAuAFcAcgBpAHQAZQBMAGkAbgBlACgAJwBTAGUAcwBoACAAYwBhAG4AbgBvAHQAIABzAHQAYQByAHQAOgAgAHIAZQB4AC0AcwBlAHMAaAAgAGkAcwAgAG4AbwB0ACAAaQBuAHMAdABhAGwAbABlAGQAIABvAG4AIAB0AGgAaQBzACAAbQBhAGMAaABpAG4AZQAuACcAKQAKAFsAQwBvAG4AcwBvAGwAZQBdADoAOgBFAHIAcgBvAHIALgBXAHIAaQB0AGUATABpAG4AZQAoACcASQBuAHMAdABhAGwAbAAgAHIAZQB4AC0AcwBlAHMAaAAuAGUAeABlACAAYQB0ACAAJQBMAE8AQwBBAEwAQQBQAFAARABBAFQAQQAlAFwAUAByAG8AZwByAGEAbQBzAFwAcgBlAHgALQBzAGUAcwBoAFwAcgBlAHgALQBzAGUAcwBoAC4AZQB4AGUALgAnACkACgBbAEMAbwBuAHMAbwBsAGUAXQA6ADoARQByAHIAbwByAC4AVwByAGkAdABlAEwAaQBuAGUAKAAnAFMAZQBlACAAIgBJAG4AcwB0AGEAbABsACAAbwBuACAAYQAgAFcAaQBuAGQAbwB3AHMAIABoAG8AcwB0ACIAIABpAG4AIAB0AGgAZQAgAHIAZQB4AC0AcwBlAHMAaAAgAGQAbwBjAHMALgAnACkACgBlAHgAaQB0ACAAMQAyADcACgA=",
}

-- Read before rex.exec launches the child. Two shortcuts may already have
-- captured the same visible session when the first child records its switch.
local function captured_history()
  local dir = os.getenv("REX_SESH_STATE_DIR")
  if not dir or dir == "" then
    local base = os.getenv("XDG_STATE_HOME")
    if not base or base == "" then
      -- Match Go's os.UserHomeDir: USERPROFILE on Windows, even when HOME
      -- is set, and HOME elsewhere.
      local home = os.getenv(config_windows and "USERPROFILE" or "HOME")
      if not home or home == "" then return "{}" end
      base = home .. "/.local/state"
    end
    dir = base .. "/rex-sesh"
  end
  local file, err, code = io.open(dir .. "/session-history.json", "r")
  if not file then
    -- Rex's Lua returns a generic status for Go file errors. Native Lua
    -- returns ENOENT directly on macOS and Linux. Windows reports a missing
    -- file or directory as "cannot find the file/path specified".
    if code == 2 or err:match(": no such file or directory$")
      or err:match("cannot find the %a+ specified%.?$") then return "{}" end
    error(err, 0)
  end
  local data, read_err = file:read("*a")
  file:close()
  return assert(data, read_err)
end

-- Each host's OS, by label, from its server. Failures are not cached.
local host_os = {}

-- Whether the machine holding ctx's session runs Windows. A host that
-- doesn't answer counts as not Windows.
local function session_on_windows(ctx)
  local host = ctx.server
  if not host or host == "" then return config_windows end
  if not host_os[host] then
    local ok, version = pcall(function() return rex.server(host).call("server.version") end)
    local platform = ok and type(version) == "table" and version.platform
    -- platform is OS_ARCH, such as windows_amd64. Read the leading letters,
    -- so another separator still gives the OS.
    host_os[host] = type(platform) == "string" and platform:match("^(%a+)") or nil
  end
  return host_os[host] == "windows"
end

local function picker(bin, ctx, focus)
  assert(ctx.block_id, "Sesh needs a focused terminal")
  local source = assert(rex.session.describe_block{ block_id = ctx.block_id })
  local window = assert(source.block.window_id, "The terminal must be in a tab")
  -- The layer's terminal runs on the machine that holds the session. On
  -- another host, START runs that host's own rex-sesh from ~/.local/bin, or
  -- says it is missing; Rex keeps a failed command's output on screen. The
  -- picker finds its own session from REX_BLOCK.
  local remote = ctx.server and ctx.server ~= ""
  local argv = { "/bin/sh", "-c", START, remote and "" or bin, "picker" }
  local shell
  -- Windows has no /bin/sh, so run bin itself on this machine, and
  -- WINDOWS_START on another host.
  if session_on_windows(ctx) then
    shell = "none"
    if remote then
      argv = WINDOWS_START
    else
      argv = { bin, "picker" }
    end
  end
  -- From a key or the palette, ctx.client_id is the app that opened the
  -- picker: the app to switch, which shows the picker's session. From the
  -- CLI it is the rex command itself, so the picker finds the app instead.
  local env
  if ctx.client_id and (ctx.origin == "key" or ctx.origin == "palette") then
    if remote then
      -- Only a fresh picker layer can use its owner to identify the app.
      -- An existing terminal may still belong to a different device.
      env = { REX_SESH_REMOTE_LAYER = "1" }
    else
      argv[#argv + 1] = "--opener"
      argv[#argv + 1] = ctx.client_id
    end
  end
  return assert(rex.session.new_layer{
    window_id = window,
    bounds = { 0.1, 0.1, 0.8, 0.8 },
    focus = focus,
    layout = rex.layout.block{
      flavor = "com.superlogical.terminal.shell",
      options = { command = argv, shell = shell, env = env },
    },
  })
end

local function last(bin, rex_bin, ctx)
  -- rex.exec runs beside this config. A layer runs on the server holding
  -- the visible session, which can have unrelated history for this app.
  local argv = { bin, "last" }
  local snapshot
  if ctx.client_id and (ctx.origin == "key" or ctx.origin == "palette") then
    argv[#argv + 1] = "--opener"
    argv[#argv + 1] = ctx.client_id
    if ctx.session_id then
      snapshot = captured_history()
      argv[#argv + 1] = "--opener-history-stdin"
      argv[#argv + 1] = "--opener-session"
      argv[#argv + 1] = ctx.session_id
      if ctx.server then
        argv[#argv + 1] = "--opener-host"
        argv[#argv + 1] = ctx.server
      end
    end
  elseif ctx.session_id then
    argv[#argv + 1] = "--context-session"
    argv[#argv + 1] = ctx.session_id
    if ctx.server then
      argv[#argv + 1] = "--context-host"
      argv[#argv + 1] = ctx.server
    end
  end
  -- A config action can run outside a terminal's PATH. Use the Rex CLI
  -- named at setup unless the server sets its own.
  local env = {}
  if rex_bin and not os.getenv("REX_BIN_DIR") and not os.getenv("REX_SESH_REX_BIN") then
    env.REX_SESH_REX_BIN = rex_bin
  end
  local result, err = rex.exec(argv, { env = env, stdin = snapshot })
  if not result then error(err, 0) end
  if not result.ok then error(result.stderr, 0) end
  return true
end

-- setup registers the sesh_picker and sesh_last actions. opts:
--   bin       path of this machine's rex-sesh executable (required)
--   key       Rex key that opens the picker, such as "ctrl+a>s"
--   last_key  Rex key that returns to the previous session
--   rex_bin   path of the Rex CLI, for a server whose PATH lacks rex
function M.setup(opts)
  assert(type(opts) == "table" and type(opts.bin) == "string" and opts.bin ~= "",
    "rex-sesh: setup needs bin, the path of the rex-sesh executable")
  local bin, rex_bin = opts.bin, opts.rex_bin

  rex.action{
    name = "sesh_picker",
    title = "Sesh: Pick Session",
    description = "Pick a Rex session to switch to.",
    keywords = "sesh session switch picker",
    -- focus = false opens the picker without moving focus to it.
    args = { focus = "boolean?" },
    run = function(ctx, args)
      return picker(bin, ctx, not (args and args.focus == false))
    end,
  }
  rex.action{
    name = "sesh_last",
    title = "Sesh: Last Session",
    description = "Switch to the previous open session in this app's rex-sesh history.",
    keywords = "sesh previous last session workspace",
    run = function(ctx) return last(bin, rex_bin, ctx) end,
  }

  if opts.key then rex.bind(opts.key, "sesh_picker") end
  if opts.last_key then rex.bind(opts.last_key, "sesh_last") end
end

return M
