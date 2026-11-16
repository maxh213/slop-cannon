# Browser server fixtures

What the pinned browser MCP server says about itself. A `browse` firing is
given this server (see docs/cartridges.md, "The browser of a `browse`
firing"), and the flags sc passes and the tools it allows were read from
these files. All come from **`@playwright/mcp@0.0.84`** (published
2026-10-31), captured on 2026-11-16.

| File | Command | What reads it |
|---|---|---|
| `help.txt` | `npx -y @playwright/mcp@0.0.84 --help` (stdout only) | `TestStewardBrowserFlagsMatchThePinnedServer` in `internal/cartridge`: every flag `cartridge.Browser.ServerArgs` passes must be an option here, and the two sentences sc's design leans on must still be in it (the origin allow-list "does not serve as a security boundary and does not affect redirects"; a file with an explicit name is resolved against the workspace root, not `--output-dir`) |
| `tools.txt` | the names in the reply to MCP `tools/list`, in the server's order, with the server started as `cartridge.Browser.ServerCommand` starts it | `TestStewardBrowsePolicyClaudeFlags` in `internal/cartridge/claude`: `claude.BrowserTools` and `claude.BrowserWithheldTools` together must be exactly this list, so a tool nobody classified cannot arrive unnoticed |

| `install-dry-run.txt` | `npx -y @playwright/mcp@0.0.84 install-browser chrome-for-testing --dry-run` (stdout only) | `TestStewardDoctorRows` in `internal/cli`: the `steward:chromium` row of `sc doctor` asks the server which Chromium it runs and where it keeps it, and reads the answer from the first block of this output. The server launches that build, not the headless shell listed after it |

`help.txt` and `tools.txt` are not machine-specific and nothing in them was
edited. In `install-dry-run.txt` the home directory was replaced with
`/home/user`; a Linux x86-64 machine printed it, and the download URLs
differ by platform.

## Raising the pin

`config.BrowserServerVersion` is the one place the version is written.

1. Pick a release published at least two weeks ago
   (`npm view @playwright/mcp time`), never `latest`.
2. Regenerate `help.txt` with the command above and read the diff: a renamed
   or removed flag, or a change to either sentence, changes
   `cartridge.Browser.ServerArgs`. Regenerate `install-dry-run.txt` too: if
   its first block no longer reads `… (playwright chromium v<N>)` followed
   by an `Install location:` line, the `steward:chromium` row of
   `sc doctor` (`doctorStewardChromiumLine` in `internal/cli/doctor.go`)
   has to learn the new shape.
3. Run the live checks, which start the real server, compare its tool list
   with `tools.txt`, try to leave the one origin it is given, and check
   that an explicit snapshot is the whole page and that a dialog can be
   answered:

   ```
   SC_BROWSER_LIVE=1 go test -run TestStewardLiveBrowser -v ./internal/cartridge/
   ```

   It needs `npx` and a Chromium. `SC_BROWSER_EXECUTABLE=<chrome binary>`
   uses a build other than the release's own; when that one is missing the
   server says where it looked and names the command that installs it
   (`npx @playwright/mcp install-browser chrome-for-testing`; give it the
   version). If the tool list changed,
   update `tools.txt` and put each new tool in one of the two lists in
   `internal/cartridge/claude/browser.go`. If a request reaches another
   origin, do not raise the pin.
4. Update the version and date here, in docs/cartridges.md and in the
   `steward.browser_command` row of docs/config.md.
