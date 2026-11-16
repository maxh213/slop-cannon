package config

import (
	"fmt"
	"regexp"
	"strconv"
)

// The browser the UX steward is given is an MCP server sc launches for each
// browse firing. The package and the version are pinned here, the one place
// the version is written.
const (
	// BrowserServerPackage is the npm package of the Playwright MCP server.
	BrowserServerPackage = "@playwright/mcp"
	// BrowserServerVersion is the exact release sc launches, published
	// 2026-10-31. It is never "latest": the flags sc passes
	// (cartridge.Browser.ServerArgs) and the tools it allows
	// (claude.BrowserTools) were read from this release's --help and tool
	// list, and a newer one may rename either. Raising it means reading
	// both again.
	BrowserServerVersion = "0.0.84"
)

// DefaultBrowserCommand is the default launcher of that server, the value
// the steward.browser_command setting starts from: the pinned Playwright MCP
// server through npx. "-y" answers npx's install question, which would
// otherwise be read from the pipe the server speaks MCP on. The command
// carries no flags of its own; sc appends the ones that make the browser
// headless, isolated and restricted to one origin.
func DefaultBrowserCommand() []string {
	return []string{"npx", "-y", BrowserServerPackage + "@" + BrowserServerVersion}
}

var viewportPattern = regexp.MustCompile(`^([1-9][0-9]{1,4})x([1-9][0-9]{1,4})$`)

// ParseViewport reads a browser viewport written "WIDTHxHEIGHT" in CSS
// pixels, for example "1280x800". Each side is 10 to 99999.
func ParseViewport(s string) (width, height int, err error) {
	m := viewportPattern.FindStringSubmatch(s)
	if m == nil {
		return 0, 0, fmt.Errorf("viewport %q is not WIDTHxHEIGHT (for example 1280x800)", s)
	}
	width, _ = strconv.Atoi(m[1])
	height, _ = strconv.Atoi(m[2])
	return width, height, nil
}
