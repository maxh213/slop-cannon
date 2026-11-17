package config

import (
	"errors"
	"fmt"
	"path"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// This file is the [steward] table: the UX steward's configuration. The
// steward uses the target's running app in a browser, so most of these keys
// say how sc starts that app (the serve contract) and what the steward is
// to look at. Like the signals keys they are effective configuration: read
// again on every start, a resume included, and never frozen into the run's
// ConfigSnapshot.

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

// Built-in defaults of the [steward] table.
const (
	// DefaultStewardEnabled is false: with no [steward] table nothing about
	// a run changes.
	DefaultStewardEnabled = false
	// DefaultStewardReadyPath is the path sc polls until the served app
	// answers 2xx.
	DefaultStewardReadyPath = "/"
	// DefaultStewardServeTimeout is how long the app has from start to its
	// first 2xx.
	DefaultStewardServeTimeout = 10 * time.Minute
	// DefaultStewardAuditEvery is how many work beads close between two
	// automatic audits.
	DefaultStewardAuditEvery = 10
	// DefaultStewardAuditMinInterval is the least time between two automatic
	// audits.
	DefaultStewardAuditMinInterval = 2 * time.Hour
	// DefaultStewardMaxBeadsPerAudit caps the beads one audit may propose.
	DefaultStewardMaxBeadsPerAudit = 3
	// DefaultStewardAuditTimeout bounds one audit firing.
	DefaultStewardAuditTimeout = 45 * time.Minute
	// DefaultStewardPlanReview has the steward review product-owner plans.
	DefaultStewardPlanReview = true
	// DefaultStewardMaxPlanRevisions is how often the product owner may
	// revise a plan before the steward's veto falls.
	DefaultStewardMaxPlanRevisions = 1
	// DefaultStewardVisualReview puts the visual lens on user-facing beads.
	DefaultStewardVisualReview = true
	// DefaultStewardVisualTimeout bounds one visual review firing.
	DefaultStewardVisualTimeout = 20 * time.Minute
	// DefaultStewardMaxServers is how many copies of the app one run serves
	// at once, audits and visual reviews together.
	DefaultStewardMaxServers = 2
)

// DefaultStewardViewports are the sizes the steward looks at a page in: a
// laptop and a phone.
func DefaultStewardViewports() []string { return []string{"1280x800", "390x844"} }

// Keys of the [steward] table, as used in [Effective.Sources] and
// [Entry.Key].
const (
	KeyStewardEnabled          = "steward.enabled"
	KeyStewardServeCommand     = "steward.serve_command"
	KeyStewardReadyPath        = "steward.ready_path"
	KeyStewardServeTimeout     = "steward.serve_timeout"
	KeyStewardFlows            = "steward.flows"
	KeyStewardPrinciples       = "steward.principles"
	KeyStewardUIPaths          = "steward.ui_paths"
	KeyStewardViewports        = "steward.viewports"
	KeyStewardAuditEvery       = "steward.audit_every"
	KeyStewardAuditMinInterval = "steward.audit_min_interval"
	KeyStewardMaxBeadsPerAudit = "steward.max_beads_per_audit"
	KeyStewardAuditTimeout     = "steward.audit_timeout"
	KeyStewardPlanReview       = "steward.plan_review"
	KeyStewardMaxPlanRevisions = "steward.max_plan_revisions"
	KeyStewardVisualReview     = "steward.visual_review"
	KeyStewardVisualTimeout    = "steward.visual_timeout"
	KeyStewardMaxServers       = "steward.max_servers"
	KeyStewardBrowserCommand   = "steward.browser_command"
)

// stewardKeys are the [steward] keys in display order.
var stewardKeys = []string{
	KeyStewardEnabled, KeyStewardServeCommand, KeyStewardReadyPath, KeyStewardServeTimeout,
	KeyStewardFlows, KeyStewardPrinciples, KeyStewardUIPaths, KeyStewardViewports,
	KeyStewardAuditEvery, KeyStewardAuditMinInterval, KeyStewardMaxBeadsPerAudit, KeyStewardAuditTimeout,
	KeyStewardPlanReview, KeyStewardMaxPlanRevisions, KeyStewardVisualReview, KeyStewardVisualTimeout,
	KeyStewardMaxServers, KeyStewardBrowserCommand,
}

func init() { scalarKeys = append(scalarKeys, stewardKeys...) }

// StewardFile is the [steward] table as it appears in a file. Pointer and
// slice fields are nil when the file does not set them.
type StewardFile struct {
	Enabled          *bool     `toml:"enabled,omitempty"`
	ServeCommand     *string   `toml:"serve_command,omitempty"`
	ReadyPath        *string   `toml:"ready_path,omitempty"`
	ServeTimeout     *Duration `toml:"serve_timeout,omitempty"`
	Flows            []string  `toml:"flows,omitempty"`
	Principles       []string  `toml:"principles,omitempty"`
	UIPaths          []string  `toml:"ui_paths,omitempty"`
	Viewports        []string  `toml:"viewports,omitempty"`
	AuditEvery       *int      `toml:"audit_every,omitempty"`
	AuditMinInterval *Duration `toml:"audit_min_interval,omitempty"`
	MaxBeadsPerAudit *int      `toml:"max_beads_per_audit,omitempty"`
	AuditTimeout     *Duration `toml:"audit_timeout,omitempty"`
	PlanReview       *bool     `toml:"plan_review,omitempty"`
	MaxPlanRevisions *int      `toml:"max_plan_revisions,omitempty"`
	VisualReview     *bool     `toml:"visual_review,omitempty"`
	VisualTimeout    *Duration `toml:"visual_timeout,omitempty"`
	MaxServers       *int      `toml:"max_servers,omitempty"`
	BrowserCommand   []string  `toml:"browser_command,omitempty"`
}

// Steward is the effective [steward] table. Every field has a value.
type Steward struct {
	// Enabled is the master switch. When it is false nothing else in the
	// table changes a run.
	Enabled bool `json:"enabled"`
	// ServeCommand starts the target's app. sc runs it with "sh -c" in the
	// worktree being served, with SC_UX_PORT, SC_UX_BASE_URL, SC_UX_ID and
	// SC_UX_KIND added to the user's environment. Required when Enabled.
	ServeCommand string `json:"serve_command"`
	// ReadyPath is polled on the served app until it answers 2xx.
	ReadyPath string `json:"ready_path"`
	// ServeTimeout is how long the app has from start to that first 2xx.
	ServeTimeout Duration `json:"serve_timeout"`
	// Flows are absolute paths of the Markdown files that describe sign-in
	// and the journeys the steward walks. At least one when Enabled.
	Flows []string `json:"flows"`
	// Principles are absolute paths of product-specific UX principle files,
	// given to the steward after the built-in ones.
	Principles []string `json:"principles"`
	// UIPaths are path globs, in the syntax and with the matching of
	// `exclude`. A bead whose diff touches one is user-facing. At least one
	// when Enabled and VisualReview.
	UIPaths []string `json:"ui_paths"`
	// Viewports are the sizes the steward looks at, each "WIDTHxHEIGHT".
	Viewports []string `json:"viewports"`
	// AuditEvery is how many work beads close between two automatic audits;
	// 0 means none.
	AuditEvery int `json:"audit_every"`
	// AuditMinInterval is the least time between two automatic audits.
	AuditMinInterval Duration `json:"audit_min_interval"`
	// MaxBeadsPerAudit caps the beads one audit may propose; an audit that
	// proposes more is rejected, never trimmed.
	MaxBeadsPerAudit int `json:"max_beads_per_audit"`
	// AuditTimeout bounds one audit firing.
	AuditTimeout Duration `json:"audit_timeout"`
	// PlanReview has the steward review product-owner plans (autopilot).
	PlanReview bool `json:"plan_review"`
	// MaxPlanRevisions is how often the product owner may revise a plan
	// before the steward's veto falls.
	MaxPlanRevisions int `json:"max_plan_revisions"`
	// VisualReview puts the visual lens on user-facing beads.
	VisualReview bool `json:"visual_review"`
	// VisualTimeout bounds one visual review firing.
	VisualTimeout Duration `json:"visual_timeout"`
	// MaxServers is how many copies of the app one run serves at once.
	MaxServers int `json:"max_servers"`
	// BrowserCommand launches the browser MCP server of a browse firing.
	BrowserCommand []string `json:"browser_command"`
}

// DefaultSteward returns the built-in [steward] table: off.
func DefaultSteward() Steward {
	return Steward{
		Enabled:          DefaultStewardEnabled,
		ReadyPath:        DefaultStewardReadyPath,
		ServeTimeout:     NewDuration(DefaultStewardServeTimeout),
		Flows:            []string{},
		Principles:       []string{},
		UIPaths:          []string{},
		Viewports:        DefaultStewardViewports(),
		AuditEvery:       DefaultStewardAuditEvery,
		AuditMinInterval: NewDuration(DefaultStewardAuditMinInterval),
		MaxBeadsPerAudit: DefaultStewardMaxBeadsPerAudit,
		AuditTimeout:     NewDuration(DefaultStewardAuditTimeout),
		PlanReview:       DefaultStewardPlanReview,
		MaxPlanRevisions: DefaultStewardMaxPlanRevisions,
		VisualReview:     DefaultStewardVisualReview,
		VisualTimeout:    NewDuration(DefaultStewardVisualTimeout),
		MaxServers:       DefaultStewardMaxServers,
		BrowserCommand:   DefaultBrowserCommand(),
	}
}

// mergeSteward applies one file's [steward] table on top of the current
// values. A list a file sets replaces the list below it: unlike vibes and
// rules, a repository's flows, viewports or browser command are the whole
// answer, not an addition to the global file's. The flows and principles
// entries are paths, resolved against the file's directory like rules; the
// ui_paths entries are globs and stay as written.
func (e *Effective) mergeSteward(f *StewardFile, base string, src Source) {
	s := &e.Steward
	set := func(key string) { e.Sources[key] = src }
	if f.Enabled != nil {
		s.Enabled = *f.Enabled
		set(KeyStewardEnabled)
	}
	if f.ServeCommand != nil {
		s.ServeCommand = *f.ServeCommand
		set(KeyStewardServeCommand)
	}
	if f.ReadyPath != nil {
		s.ReadyPath = *f.ReadyPath
		set(KeyStewardReadyPath)
	}
	if f.ServeTimeout != nil {
		s.ServeTimeout = *f.ServeTimeout
		set(KeyStewardServeTimeout)
	}
	if f.Flows != nil {
		s.Flows = mergeList(nil, f.Flows, base)
		set(KeyStewardFlows)
	}
	if f.Principles != nil {
		s.Principles = mergeList(nil, f.Principles, base)
		set(KeyStewardPrinciples)
	}
	if f.UIPaths != nil {
		s.UIPaths = MergeExcludes(nil, f.UIPaths)
		set(KeyStewardUIPaths)
	}
	if f.Viewports != nil {
		s.Viewports = MergeExcludes(nil, f.Viewports)
		set(KeyStewardViewports)
	}
	if f.AuditEvery != nil {
		s.AuditEvery = *f.AuditEvery
		set(KeyStewardAuditEvery)
	}
	if f.AuditMinInterval != nil {
		s.AuditMinInterval = *f.AuditMinInterval
		set(KeyStewardAuditMinInterval)
	}
	if f.MaxBeadsPerAudit != nil {
		s.MaxBeadsPerAudit = *f.MaxBeadsPerAudit
		set(KeyStewardMaxBeadsPerAudit)
	}
	if f.AuditTimeout != nil {
		s.AuditTimeout = *f.AuditTimeout
		set(KeyStewardAuditTimeout)
	}
	if f.PlanReview != nil {
		s.PlanReview = *f.PlanReview
		set(KeyStewardPlanReview)
	}
	if f.MaxPlanRevisions != nil {
		s.MaxPlanRevisions = *f.MaxPlanRevisions
		set(KeyStewardMaxPlanRevisions)
	}
	if f.VisualReview != nil {
		s.VisualReview = *f.VisualReview
		set(KeyStewardVisualReview)
	}
	if f.VisualTimeout != nil {
		s.VisualTimeout = *f.VisualTimeout
		set(KeyStewardVisualTimeout)
	}
	if f.MaxServers != nil {
		s.MaxServers = *f.MaxServers
		set(KeyStewardMaxServers)
	}
	if f.BrowserCommand != nil {
		s.BrowserCommand = append([]string{}, f.BrowserCommand...)
		set(KeyStewardBrowserCommand)
	}
}

// The three things an enabled steward cannot work without. They are
// sentinels so the command layer can tell "the steward is not set up" from
// any other configuration error and say how to finish setting it up.
var (
	// ErrStewardNeedsServeCommand is steward.enabled without a command to
	// start the app.
	ErrStewardNeedsServeCommand = errors.New("must be set when steward.enabled is true: it is the command that starts the app the steward looks at")
	// ErrStewardNeedsFlows is steward.enabled without a flows file.
	ErrStewardNeedsFlows = errors.New("must list at least one file when steward.enabled is true: the flows are the journeys the steward walks")
	// ErrStewardNeedsUIPaths is steward.visual_review without a glob that
	// says which changes a person can see.
	ErrStewardNeedsUIPaths = errors.New("must list at least one path glob while steward.visual_review is true: a change is user-facing when its diff touches one")
)

// validateSteward checks the merged [steward] table. The value rules hold
// whether or not the steward is enabled, so a typo is caught on the day it
// is written rather than on the day the steward is switched on; the three
// requirements only bind when it is.
func (e *Effective) validateSteward() error {
	s := e.Steward
	fail := func(key, msg string) error {
		return &ValidationError{Path: e.pathOf(key), Key: key, Msg: msg}
	}
	positive := func(key string, d Duration) error {
		if d.Duration() <= 0 {
			return fail(key, "must be a positive duration")
		}
		return nil
	}
	for _, c := range []struct {
		key string
		d   Duration
	}{
		{KeyStewardServeTimeout, s.ServeTimeout},
		{KeyStewardAuditMinInterval, s.AuditMinInterval},
		{KeyStewardAuditTimeout, s.AuditTimeout},
		{KeyStewardVisualTimeout, s.VisualTimeout},
	} {
		if err := positive(c.key, c.d); err != nil {
			return err
		}
	}
	if !strings.HasPrefix(s.ReadyPath, "/") || strings.ContainsAny(s.ReadyPath, " \t\r\n") {
		return fail(KeyStewardReadyPath, fmt.Sprintf("%q must be a URL path that starts with \"/\": sc appends it to the served app's base URL", s.ReadyPath))
	}
	if len(s.Viewports) == 0 {
		return fail(KeyStewardViewports, "must name at least one viewport, for example [\"1280x800\"]")
	}
	for _, v := range s.Viewports {
		if _, _, err := ParseViewport(v); err != nil {
			return fail(KeyStewardViewports, err.Error())
		}
	}
	for _, p := range s.UIPaths {
		if _, err := path.Match(strings.Trim(p, "/"), "probe"); err != nil {
			return fail(KeyStewardUIPaths, fmt.Sprintf("pattern %q is not a valid glob (it takes path.Match syntax, like `exclude`)", p))
		}
	}
	if s.AuditEvery < 0 {
		return fail(KeyStewardAuditEvery, "must not be negative (0 means no automatic audits)")
	}
	if s.MaxBeadsPerAudit < 1 {
		return fail(KeyStewardMaxBeadsPerAudit, "must be at least 1")
	}
	if s.MaxPlanRevisions < 0 {
		return fail(KeyStewardMaxPlanRevisions, "must not be negative (0 means the steward's first objection is final)")
	}
	if s.MaxServers < 1 {
		return fail(KeyStewardMaxServers, "must be at least 1")
	}
	if len(s.BrowserCommand) == 0 || strings.TrimSpace(s.BrowserCommand[0]) == "" {
		return fail(KeyStewardBrowserCommand, fmt.Sprintf("must name the command that starts the browser server; the default is %s", formatList(DefaultBrowserCommand())))
	}
	if !s.Enabled {
		return nil
	}
	// A requirement names the key that is missing and the file that turned
	// the steward on, which is where the missing key belongs.
	need := func(key string, err error) error {
		return &ValidationError{Path: e.pathOf(KeyStewardEnabled), Key: key, Msg: err.Error()}
	}
	if strings.TrimSpace(s.ServeCommand) == "" {
		return need(KeyStewardServeCommand, ErrStewardNeedsServeCommand)
	}
	if len(s.Flows) == 0 {
		return need(KeyStewardFlows, ErrStewardNeedsFlows)
	}
	if s.VisualReview && len(s.UIPaths) == 0 {
		return need(KeyStewardUIPaths, ErrStewardNeedsUIPaths)
	}
	return nil
}

// StewardFileError is a flows or principles file the steward cannot be
// given: missing, not a regular file, not UTF-8 text, or over the size
// limit. These are the rules of a rules file ([ValidatePromptFile]).
type StewardFileError struct {
	// Key is KeyStewardFlows or KeyStewardPrinciples.
	Key string
	// File is the absolute path that failed.
	File string
	// Err is what is wrong with it.
	Err error
}

// Error implements error as "<key>: <problem>"; the problem names the file.
func (e *StewardFileError) Error() string { return e.Key + ": " + e.Err.Error() }

// Unwrap exposes the underlying problem.
func (e *StewardFileError) Unwrap() error { return e.Err }

// CheckFiles reports every flows and principles file that cannot be read as
// a prompt file, in order. Like a rules file, such a file is checked when
// it is about to be used, not when the configuration is loaded, so that
// `sc config show` and `sc doctor` can still describe a configuration whose
// file has gone missing.
func (s Steward) CheckFiles() []*StewardFileError {
	var out []*StewardFileError
	for _, group := range []struct {
		key   string
		files []string
	}{{KeyStewardFlows, s.Flows}, {KeyStewardPrinciples, s.Principles}} {
		for _, f := range group.files {
			if err := ValidatePromptFile(f); err != nil {
				out = append(out, &StewardFileError{Key: group.key, File: f, Err: err})
			}
		}
	}
	return out
}

// stewardEntries adds the `sc config show` rows of the [steward] table.
func (e *Effective) stewardEntries(add func(key, value string, src Source)) {
	s := e.Steward
	values := map[string]string{
		KeyStewardEnabled:          strconv.FormatBool(s.Enabled),
		KeyStewardServeCommand:     s.ServeCommand,
		KeyStewardReadyPath:        s.ReadyPath,
		KeyStewardServeTimeout:     s.ServeTimeout.String(),
		KeyStewardFlows:            formatList(s.Flows),
		KeyStewardPrinciples:       formatList(s.Principles),
		KeyStewardUIPaths:          formatList(s.UIPaths),
		KeyStewardViewports:        formatList(s.Viewports),
		KeyStewardAuditEvery:       strconv.Itoa(s.AuditEvery),
		KeyStewardAuditMinInterval: s.AuditMinInterval.String(),
		KeyStewardMaxBeadsPerAudit: strconv.Itoa(s.MaxBeadsPerAudit),
		KeyStewardAuditTimeout:     s.AuditTimeout.String(),
		KeyStewardPlanReview:       strconv.FormatBool(s.PlanReview),
		KeyStewardMaxPlanRevisions: strconv.Itoa(s.MaxPlanRevisions),
		KeyStewardVisualReview:     strconv.FormatBool(s.VisualReview),
		KeyStewardVisualTimeout:    s.VisualTimeout.String(),
		KeyStewardMaxServers:       strconv.Itoa(s.MaxServers),
		KeyStewardBrowserCommand:   formatList(s.BrowserCommand),
	}
	for _, key := range stewardKeys {
		add(key, values[key], e.Sources[key])
	}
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
