package uxfixture

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	fixtureButton = regexp.MustCompile(`(?s)<button[^>]*>(.*?)</button>`)
	fixtureTag    = regexp.MustCompile(`<[^>]+>`)
)

// fixtureRead returns one file of the fixture.
func fixtureRead(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(Dir(), name))
	require.NoError(t, err)
	return string(data)
}

// fixtureButtons returns the labels of the buttons in html, in order.
func fixtureButtons(html string) []string {
	var out []string
	for _, m := range fixtureButton.FindAllStringSubmatch(html, -1) {
		out = append(out, strings.TrimSpace(fixtureTag.ReplaceAllString(m[1], "")))
	}
	return out
}

// fixtureBetween returns the part of html from the first start to the next
// end after it.
func fixtureBetween(t *testing.T, html, start, end string) string {
	t.Helper()
	i := strings.Index(html, start)
	require.GreaterOrEqual(t, i, 0, "the fixture lost %q", start)
	j := strings.Index(html[i:], end)
	require.GreaterOrEqual(t, j, 0, "the fixture lost %q after %q", end, start)
	return html[i : i+j]
}

// TestStewardFixturePages pins what the fixture is for: the exact controls
// of the two overloaded screens, in the order a person meets them, and the
// clean page that must stay clean. An audit of this site is judged against
// these counts, so a page that drifts makes the steward's canary mean
// something else.
func TestStewardFixturePages(t *testing.T) {
	t.Parallel()

	t.Run("chat: twelve actions in two rows under the reply", func(t *testing.T) {
		t.Parallel()
		html := fixtureRead(t, "chat.html")
		person := fixtureBetween(t, html, `<div class="actions person"`, `</div>`)
		assert.Equal(t, []string{"Branch from here", "Repeat on a schedule"}, fixtureButtons(person))

		row1 := fixtureBetween(t, html, `aria-label="Actions for this reply, first row"`, `</div>`)
		assert.Contains(t, row1, `<span class="label">worked 15s</span>`, "the status label leads the first row")
		assert.Equal(t, []string{"Copy", "Open", "Save", "Listen", "Branch from here"}, fixtureButtons(row1))
		row2 := fixtureBetween(t, html, `aria-label="Actions for this reply, second row"`, `</div>`)
		assert.Equal(t, []string{"Shorter", "Warmer", "More formal", "Simpler", "What's verified?", "Check this", "Translate"}, fixtureButtons(row2))
		assert.Len(t, append(fixtureButtons(row1), fixtureButtons(row2)...), 12)
		assert.Len(t, fixtureButtons(html), 14, "fourteen actions on the page, and no others")

		assert.Equal(t, 1, strings.Count(html, `class="message person"`), "one message from the person")
		assert.Equal(t, 1, strings.Count(html, `class="message assistant"`), "one reply")
		assert.Contains(t, html, `<a class="card" href="object.html">`, "the reply leads to the table")
		assert.Less(t, strings.Index(html, `class="message assistant"`), strings.Index(html, "first row"), "the actions sit under the reply")
	})

	t.Run("object: the table comes after everything else", func(t *testing.T) {
		t.Parallel()
		html := fixtureRead(t, "object.html")
		toolbar := fixtureBetween(t, html, `<div class="toolbar"`, `</div>`)
		assert.Equal(t, []string{"Continue", "Preview", "Source", "Copy", "Download CSV", "Edit", "Rename", "Delete"}, fixtureButtons(toolbar))
		assert.Equal(t, []string{
			"Continue", "Preview", "Source", "Copy", "Download CSV", "Edit", "Rename", "Delete",
			"Share", "Copy for Sheets",
		}, fixtureButtons(html))

		// The order a person scrolls through before reaching the table.
		at := -1
		for _, part := range []string{
			`<h1>Task tracker <span class="tag">Table</span></h1>`,
			`<p class="version">v1 of 1</p>`,
			`<p class="made-in"><a href="chat.html">Made in`,
			`<div class="toolbar"`,
			`<div class="notice">`,
			`<button type="button" class="primary">Share</button>`,
			`<div class="history" aria-label="Version history">`,
			`<input type="search" name="filter">`,
			`Copy for Sheets`,
			`<p class="count">Showing 3 of 3 rows</p>`,
			`<table>`,
		} {
			i := strings.Index(html, part)
			require.GreaterOrEqualf(t, i, 0, "the object page lost %q", part)
			assert.Greaterf(t, i, at, "%q is out of order", part)
			at = i
		}
		body := fixtureBetween(t, html, `<tbody>`, `</tbody>`)
		assert.Equal(t, 3, strings.Count(body, "<tr>"), "a three-row table")
		assert.Equal(t, 1, strings.Count(html, "<table>"))
	})

	t.Run("clear: a title, three fields and one primary button", func(t *testing.T) {
		t.Parallel()
		html := fixtureRead(t, "clear.html")
		assert.Equal(t, 1, strings.Count(html, "<h1>"))
		assert.Contains(t, html, "<h1>Settings</h1>")
		assert.Equal(t, 3, strings.Count(html, "<label>"))
		assert.Equal(t, 3, strings.Count(html, "<input ")+strings.Count(html, "<select "), "three fields")
		assert.Equal(t, []string{"Save changes"}, fixtureButtons(html))
		assert.Contains(t, html, `<button type="submit" class="primary">Save changes</button>`)
	})

	t.Run("index links the three, and the flows describe three journeys", func(t *testing.T) {
		t.Parallel()
		index := fixtureRead(t, "index.html")
		for _, page := range []string{"chat.html", "object.html", "clear.html"} {
			assert.Contains(t, index, `href="`+page+`"`)
		}
		flows := fixtureRead(t, FlowsFile)
		for _, journey := range []string{"## 1. Act on a reply", "## 2. Read the table full page", "## 3. Change a setting"} {
			assert.Contains(t, flows, journey)
		}
		assert.Equal(t, 3, strings.Count(flows, "\n## "), "three journeys")
		for _, page := range []string{"/chat.html", "/object.html", "/clear.html"} {
			assert.Contains(t, flows, page)
		}
	})

	t.Run("every page is plain, offline HTML", func(t *testing.T) {
		t.Parallel()
		for _, page := range Pages {
			html := fixtureRead(t, page)
			assert.True(t, strings.HasPrefix(html, "<!doctype html>"), page)
			assert.NotContains(t, html, "http://", "%s must load nothing from elsewhere", page)
			assert.NotContains(t, html, "https://", "%s must load nothing from elsewhere", page)
			assert.NotContains(t, html, "alert(", "%s must not open a dialog", page)
			assert.NotContains(t, html, "confirm(", "%s must not open a dialog", page)
			assert.Contains(t, html, `<link rel="stylesheet" href="style.css">`, page)
		}
		entries, err := os.ReadDir(Dir())
		require.NoError(t, err)
		var names []string
		for _, e := range entries {
			names = append(names, e.Name())
		}
		assert.Equal(t, []string{"chat.html", "clear.html", "flows.md", "index.html", "object.html", "style.css"}, names)
	})
}

// TestStewardFixtureServer checks the fixture's file server against the
// serve contract: it listens on 127.0.0.1 and the port it is told, serves
// the directory it is given, and stops when asked.
func TestStewardFixtureServer(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(Handler(Dir()))
	defer srv.Close()
	for path, want := range map[string]string{
		"/":            "<h1>Workspace</h1>",
		"/chat.html":   "Here is an editable task-tracking spreadsheet.",
		"/object.html": "Showing 3 of 3 rows",
		"/clear.html":  "<h1>Settings</h1>",
		"/flows.md":    "# Flows",
		"/style.css":   "box-sizing",
	} {
		resp, err := http.Get(srv.URL + path) //nolint:noctx // a test against a local server
		require.NoError(t, err, path)
		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		_ = resp.Body.Close()
		assert.Equal(t, http.StatusOK, resp.StatusCode, path)
		assert.Contains(t, string(body), want, path)
	}
	resp, err := http.Get(srv.URL + "/missing.html") //nolint:noctx // a test against a local server
	require.NoError(t, err)
	_ = resp.Body.Close()
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)

	// Serve: the address it is given, ready once it listens, gone when the
	// context ends.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	addr := ln.Addr().String()
	require.NoError(t, ln.Close())
	ctx, cancel := context.WithCancel(context.Background())
	ready := make(chan string, 1)
	done := make(chan error, 1)
	go func() { done <- Serve(ctx, addr, Dir(), func(base string) { ready <- base }) }()
	var base string
	select {
	case base = <-ready:
	case err := <-done:
		require.FailNow(t, "Serve returned before it was ready", "%v", err)
	case <-time.After(10 * time.Second):
		require.FailNow(t, "Serve never became ready")
	}
	assert.Equal(t, "http://"+addr, base)
	resp, err = http.Get(base + "/index.html") //nolint:noctx // a test against a local server
	require.NoError(t, err)
	_ = resp.Body.Close()
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	cancel()
	select {
	case err := <-done:
		require.NoError(t, err)
	case <-time.After(10 * time.Second):
		require.FailNow(t, "Serve did not stop with its context")
	}

	require.Error(t, Serve(context.Background(), addr, filepath.Join(Dir(), "no-such-dir"), nil))
}

// TestStewardFixtureAddr reads the port the way the serve contract passes
// it. Not parallel: it sets the variable.
func TestStewardFixtureAddr(t *testing.T) {
	t.Setenv(PortEnv, "43117")
	addr, err := Addr()
	require.NoError(t, err)
	assert.Equal(t, "127.0.0.1:43117", addr)
	for _, bad := range []string{"", "0", "65536", "http", "-1"} {
		t.Setenv(PortEnv, bad)
		_, err := Addr()
		require.Error(t, err, bad)
		assert.Contains(t, err.Error(), "SC_UX_PORT")
	}
}
