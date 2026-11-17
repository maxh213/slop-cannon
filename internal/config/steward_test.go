package config

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// stewardEnabledTOML is the smallest [steward] table that switches the
// steward on: the three things it cannot work without, and nothing else.
const stewardEnabledTOML = `[steward]
enabled = true
serve_command = "make serve"
flows = ["flows.md"]
ui_paths = ["web/**"]
`

// stewardWith returns stewardEnabledTOML with one line replaced (when the
// key is already there) or added.
func stewardWith(line string) string {
	key, _, _ := strings.Cut(line, " =")
	var out []string
	replaced := false
	for _, l := range strings.Split(strings.TrimRight(stewardEnabledTOML, "\n"), "\n") {
		if strings.HasPrefix(l, key+" =") {
			out = append(out, line)
			replaced = true
			continue
		}
		out = append(out, l)
	}
	if !replaced {
		out = append(out, line)
	}
	return strings.Join(out, "\n") + "\n"
}

// stewardWithout returns stewardEnabledTOML with key's line removed.
func stewardWithout(key string) string {
	var out []string
	for _, l := range strings.Split(strings.TrimRight(stewardEnabledTOML, "\n"), "\n") {
		if !strings.HasPrefix(l, key+" =") {
			out = append(out, l)
		}
	}
	return strings.Join(out, "\n") + "\n"
}

// TestStewardConfigValidation walks every rule of the [steward] table: the
// defaults, the value rules (which hold whether or not the steward is on),
// the three requirements of an enabled steward, the file rules of flows and
// principles, and how the two layers combine.
func TestStewardConfigValidation(t *testing.T) {
	t.Run("defaults: off, and nothing is required", func(t *testing.T) {
		repoRoot, _, _ := configTestEnv(t)
		eff, err := Load(repoRoot)
		require.NoError(t, err)
		assert.Equal(t, Steward{
			Enabled: false, ServeCommand: "", ReadyPath: "/", ServeTimeout: NewDuration(10 * time.Minute),
			Flows: []string{}, Principles: []string{}, UIPaths: []string{},
			Viewports:  []string{"1280x800", "390x844"},
			AuditEvery: 10, AuditMinInterval: NewDuration(2 * time.Hour), MaxBeadsPerAudit: 3, AuditTimeout: NewDuration(45 * time.Minute),
			PlanReview: true, MaxPlanRevisions: 1, VisualReview: true, VisualTimeout: NewDuration(20 * time.Minute),
			MaxServers: 2, BrowserCommand: []string{"npx", "-y", "@playwright/mcp@0.0.84"},
		}, eff.Steward)
		assert.Equal(t, DefaultSteward(), eff.Steward)
		for _, key := range stewardKeys {
			assert.Equal(t, SourceDefault, eff.Sources[key], key)
		}
		assert.Empty(t, eff.Steward.CheckFiles())
		// The run's frozen snapshot holds nothing of it: the table is read
		// again on every start, a resume included.
		assert.Equal(t, Defaults().Snapshot(), eff.Snapshot())
	})

	t.Run("the smallest enabled table loads", func(t *testing.T) {
		repoRoot, _, repoPath := configTestEnv(t)
		configWrite(t, repoPath, stewardEnabledTOML)
		eff, err := Load(repoRoot)
		require.NoError(t, err)
		assert.True(t, eff.Steward.Enabled)
		assert.Equal(t, "make serve", eff.Steward.ServeCommand)
		assert.Equal(t, []string{filepath.Join(filepath.Dir(repoPath), "flows.md")}, eff.Steward.Flows)
		assert.Equal(t, []string{"web/**"}, eff.Steward.UIPaths)
		assert.Equal(t, SourceRepo, eff.Sources[KeyStewardEnabled])
		assert.Equal(t, SourceDefault, eff.Sources[KeyStewardViewports])
	})

	rules := []struct {
		name, toml, wantKey, wantMsg string
	}{
		// Requirements of an enabled steward.
		{"enabled without a serve command", stewardWithout("serve_command"), KeyStewardServeCommand, "must be set when steward.enabled is true"},
		{"enabled with a blank serve command", stewardWith(`serve_command = "  "`), KeyStewardServeCommand, "must be set when steward.enabled is true"},
		{"enabled without flows", stewardWithout("flows"), KeyStewardFlows, "must list at least one file when steward.enabled is true"},
		{"enabled with an empty flows list", stewardWith(`flows = []`), KeyStewardFlows, "must list at least one file when steward.enabled is true"},
		{"visual review without ui_paths", stewardWithout("ui_paths"), KeyStewardUIPaths, "must list at least one path glob while steward.visual_review is true"},
		{"visual review with only a blank ui_path", stewardWith(`ui_paths = [" "]`), KeyStewardUIPaths, "must list at least one path glob while steward.visual_review is true"},
		// Value rules.
		{"ready_path without a leading slash", stewardWith(`ready_path = "healthz"`), KeyStewardReadyPath, `must be a URL path that starts with "/"`},
		{"empty ready_path", stewardWith(`ready_path = ""`), KeyStewardReadyPath, `must be a URL path that starts with "/"`},
		{"ready_path with a space", stewardWith(`ready_path = "/a b"`), KeyStewardReadyPath, `must be a URL path that starts with "/"`},
		{"zero serve_timeout", stewardWith(`serve_timeout = "0s"`), KeyStewardServeTimeout, "must be a positive duration"},
		{"negative serve_timeout", stewardWith(`serve_timeout = "-1m"`), KeyStewardServeTimeout, "must be a positive duration"},
		{"zero audit_min_interval", stewardWith(`audit_min_interval = "0s"`), KeyStewardAuditMinInterval, "must be a positive duration"},
		{"zero audit_timeout", stewardWith(`audit_timeout = "0s"`), KeyStewardAuditTimeout, "must be a positive duration"},
		{"zero visual_timeout", stewardWith(`visual_timeout = "0s"`), KeyStewardVisualTimeout, "must be a positive duration"},
		{"no viewport", stewardWith(`viewports = []`), KeyStewardViewports, "must name at least one viewport"},
		{"viewport with a comma", stewardWith(`viewports = ["1280,800"]`), KeyStewardViewports, `viewport "1280,800" is not WIDTHxHEIGHT`},
		{"one bad viewport among good ones", stewardWith(`viewports = ["1280x800", "phone"]`), KeyStewardViewports, `viewport "phone" is not WIDTHxHEIGHT`},
		{"viewport of zero", stewardWith(`viewports = ["0x800"]`), KeyStewardViewports, `is not WIDTHxHEIGHT`},
		{"malformed ui_path glob", stewardWith(`ui_paths = ["web/[a-z"]`), KeyStewardUIPaths, `pattern "web/[a-z" is not a valid glob`},
		{"negative audit_every", stewardWith(`audit_every = -1`), KeyStewardAuditEvery, "must not be negative"},
		{"zero max_beads_per_audit", stewardWith(`max_beads_per_audit = 0`), KeyStewardMaxBeadsPerAudit, "must be at least 1"},
		{"negative max_plan_revisions", stewardWith(`max_plan_revisions = -1`), KeyStewardMaxPlanRevisions, "must not be negative"},
		{"zero max_servers", stewardWith(`max_servers = 0`), KeyStewardMaxServers, "must be at least 1"},
		{"empty browser_command", stewardWith(`browser_command = []`), KeyStewardBrowserCommand, "must name the command that starts the browser server"},
		{"blank browser_command", stewardWith(`browser_command = [" ", "x"]`), KeyStewardBrowserCommand, "must name the command that starts the browser server"},
	}
	for _, tc := range rules {
		t.Run(tc.name, func(t *testing.T) {
			repoRoot, _, repoPath := configTestEnv(t)
			configWrite(t, repoPath, tc.toml)
			_, err := Load(repoRoot)
			var ve *ValidationError
			require.ErrorAs(t, err, &ve, "got %v", err)
			assert.Equal(t, tc.wantKey, ve.Key)
			assert.Contains(t, ve.Msg, tc.wantMsg)
			assert.Equal(t, repoPath, ve.Path, "the error names the file that set the value")
		})
	}

	t.Run("the limits of each rule are accepted", func(t *testing.T) {
		repoRoot, _, repoPath := configTestEnv(t)
		configWrite(t, repoPath, stewardEnabledTOML+`audit_every = 0
max_beads_per_audit = 1
max_plan_revisions = 0
max_servers = 1
viewports = ["10x10", "99999x99999"]
ready_path = "/healthz?probe=1"
serve_timeout = "1s"
`)
		eff, err := Load(repoRoot)
		require.NoError(t, err)
		assert.Zero(t, eff.Steward.AuditEvery)
		assert.Equal(t, []string{"10x10", "99999x99999"}, eff.Steward.Viewports)
	})

	t.Run("the value rules hold while the steward is off", func(t *testing.T) {
		repoRoot, _, repoPath := configTestEnv(t)
		configWrite(t, repoPath, "[steward]\nmax_servers = 0\n")
		_, err := Load(repoRoot)
		var ve *ValidationError
		require.ErrorAs(t, err, &ve)
		assert.Equal(t, KeyStewardMaxServers, ve.Key)
	})

	t.Run("the requirements do not bind while the steward is off", func(t *testing.T) {
		repoRoot, _, repoPath := configTestEnv(t)
		configWrite(t, repoPath, "[steward]\nenabled = false\nvisual_review = true\n")
		eff, err := Load(repoRoot)
		require.NoError(t, err)
		assert.False(t, eff.Steward.Enabled)
	})

	t.Run("ui_paths are not required without visual review", func(t *testing.T) {
		repoRoot, _, repoPath := configTestEnv(t)
		configWrite(t, repoPath, stewardWithout("ui_paths")+"visual_review = false\n")
		eff, err := Load(repoRoot)
		require.NoError(t, err)
		assert.Empty(t, eff.Steward.UIPaths)
	})

	t.Run("a requirement met by the other layer is met", func(t *testing.T) {
		repoRoot, globalPath, repoPath := configTestEnv(t)
		configWrite(t, globalPath, "[steward]\nserve_command = \"make serve\"\nflows = [\"flows.md\"]\nui_paths = [\"web/**\"]\nviewports = [\"1440x900\"]\n")
		configWrite(t, repoPath, "[steward]\nenabled = true\nviewports = [\"390x844\"]\n")
		eff, err := Load(repoRoot)
		require.NoError(t, err)
		assert.True(t, eff.Steward.Enabled)
		assert.Equal(t, []string{filepath.Join(filepath.Dir(globalPath), "flows.md")}, eff.Steward.Flows,
			"a path resolves against the file that wrote it")
		assert.Equal(t, []string{"390x844"}, eff.Steward.Viewports, "a list is replaced by the higher layer, not unioned")
		assert.Equal(t, SourceRepo, eff.Sources[KeyStewardViewports])
		assert.Equal(t, SourceGlobal, eff.Sources[KeyStewardFlows])
	})

	t.Run("an unknown key in the table is a parse error", func(t *testing.T) {
		repoRoot, _, repoPath := configTestEnv(t)
		configWrite(t, repoPath, "[steward]\nserve_cmd = \"x\"\n")
		_, err := Load(repoRoot)
		var pe *ParseError
		require.ErrorAs(t, err, &pe)
		assert.Contains(t, pe.Msg, `unknown key "steward.serve_cmd"`)
	})

	// flows and principles follow the rules of a rules file: the path
	// resolves against the config file, and the file must exist, be a
	// regular file, be UTF-8 text and be at most 64 KiB. Like a rules file
	// it is checked when it is about to be used, so a missing one does not
	// stop the configuration loading.
	t.Run("flows and principles files", func(t *testing.T) {
		repoRoot, _, repoPath := configTestEnv(t)
		dir := filepath.Dir(repoPath)
		write := func(name string, data []byte) string {
			p := filepath.Join(dir, name)
			require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o755))
			require.NoError(t, os.WriteFile(p, data, 0o644))
			return p
		}
		good := write("flows.md", []byte("# Flows\n\n1. Open the home page.\n"))
		exact := write("exact.md", bytes.Repeat([]byte("a"), MaxPromptFileSize))
		big := write("big.md", bytes.Repeat([]byte("a"), MaxPromptFileSize+1))
		binary := write("binary.md", []byte{0xff, 0xfe, 0x00})
		nul := write("nul.md", []byte("text\x00more"))
		require.NoError(t, os.MkdirAll(filepath.Join(dir, "a-directory.md"), 0o755))
		configWrite(t, repoPath, `[steward]
enabled = true
serve_command = "make serve"
ui_paths = ["web/**"]
flows = ["flows.md", "missing.md", "a-directory.md", "exact.md"]
principles = ["big.md", "binary.md", "nul.md", "`+good+`"]
`)
		eff, err := Load(repoRoot)
		require.NoError(t, err, "a missing flows file does not stop the configuration loading")

		problems := eff.Steward.CheckFiles()
		type row struct{ key, file, msg string }
		var got []row
		for _, p := range problems {
			got = append(got, row{p.Key, p.File, p.Err.Error()})
			assert.Equal(t, p.Key+": "+p.Err.Error(), p.Error())
		}
		require.Len(t, got, 5, "%v", got)
		assert.Equal(t, KeyStewardFlows, got[0].key)
		assert.Equal(t, filepath.Join(dir, "missing.md"), got[0].file)
		assert.Contains(t, got[0].msg, "no such file or directory")
		assert.Equal(t, row{KeyStewardFlows, filepath.Join(dir, "a-directory.md"), filepath.Join(dir, "a-directory.md") + ": not a regular file"}, got[1])
		assert.Equal(t, KeyStewardPrinciples, got[2].key)
		assert.Equal(t, big, got[2].file)
		assert.Contains(t, got[2].msg, "exceeds the 64 KiB limit")
		assert.Equal(t, row{KeyStewardPrinciples, binary, binary + ": not valid UTF-8 text"}, got[3])
		assert.Equal(t, row{KeyStewardPrinciples, nul, nul + ": contains NUL bytes; not a text file"}, got[4])
		// The file at exactly the limit, and the absolute path, are fine.
		for _, p := range problems {
			assert.NotEqual(t, exact, p.File)
			assert.NotEqual(t, good, p.File)
		}
	})

	t.Run("sc config show lists every key with its source", func(t *testing.T) {
		repoRoot, _, repoPath := configTestEnv(t)
		configWrite(t, repoPath, stewardEnabledTOML)
		eff, err := Load(repoRoot)
		require.NoError(t, err)
		byKey := map[string]Entry{}
		var order []string
		for _, e := range eff.Entries() {
			byKey[e.Key] = e
			if strings.HasPrefix(e.Key, "steward.") {
				order = append(order, e.Key)
			}
		}
		assert.Equal(t, stewardKeys, order)
		assert.Len(t, stewardKeys, 18, "one row per key of the table")
		assert.Equal(t, Entry{Key: KeyStewardEnabled, Value: "true", Source: SourceRepo}, byKey[KeyStewardEnabled])
		assert.Equal(t, Entry{Key: KeyStewardServeCommand, Value: "make serve", Source: SourceRepo}, byKey[KeyStewardServeCommand])
		assert.Equal(t, Entry{Key: KeyStewardViewports, Value: "[1280x800, 390x844]", Source: SourceDefault}, byKey[KeyStewardViewports])
		assert.Equal(t, Entry{Key: KeyStewardServeTimeout, Value: "10m", Source: SourceDefault}, byKey[KeyStewardServeTimeout])
		assert.Equal(t, Entry{Key: KeyStewardBrowserCommand, Value: "[npx, -y, @playwright/mcp@0.0.84]", Source: SourceDefault}, byKey[KeyStewardBrowserCommand])
	})
}
