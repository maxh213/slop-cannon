package domain

import (
	"encoding/json"
	"strings"
)

// This file is the UX steward's audit: what it reports after walking the
// running product (the `ux_audit` message). The steward proposes; sc checks
// every part of the report before acting on any of it (agents.ValidateAudit).

// UXAssessment is the steward's verdict on one screen's load.
type UXAssessment string

// The assessments, lightest first.
const (
	// UXClear is a screen whose purpose is not competing with anything.
	UXClear UXAssessment = "clear"
	// UXBusy is a screen that is heavier than it should be but usable.
	UXBusy UXAssessment = "busy"
	// UXOverloaded is a screen whose controls bury what it is for.
	UXOverloaded UXAssessment = "overloaded"
)

var uxAssessmentEnum = enum[UXAssessment]{kind: "UX assessment", values: []UXAssessment{UXClear, UXBusy, UXOverloaded}}

// UXAssessments returns every assessment in declaration order.
func UXAssessments() []UXAssessment { return uxAssessmentEnum.all() }

// Valid reports whether a is one of the declared assessments.
func (a UXAssessment) Valid() bool { return uxAssessmentEnum.valid(a) }

// UXPrinciple names the principle a finding relies on. They are the
// thirteen principles of the steward's role template, in its order.
type UXPrinciple string

// The principles.
const (
	UXPrinciplePurpose               UXPrinciple = "purpose"
	UXPrincipleChoiceOverload        UXPrinciple = "choice_overload"
	UXPrincipleProgressiveDisclosure UXPrinciple = "progressive_disclosure"
	UXPrincipleHierarchy             UXPrinciple = "hierarchy"
	UXPrincipleGrouping              UXPrinciple = "grouping"
	UXPrinciplePlacement             UXPrinciple = "placement"
	UXPrincipleContentFirst          UXPrinciple = "content_first"
	UXPrincipleConsistency           UXPrinciple = "consistency"
	UXPrincipleConservation          UXPrinciple = "conservation_of_complexity"
	UXPrincipleMinimalism            UXPrinciple = "minimalism"
	UXPrincipleTargets               UXPrinciple = "targets_and_touch"
	UXPrincipleAccessibility         UXPrinciple = "accessibility"
	UXPrincipleEmptyStates           UXPrinciple = "empty_states"
)

var uxPrincipleEnum = enum[UXPrinciple]{kind: "UX principle", values: []UXPrinciple{
	UXPrinciplePurpose, UXPrincipleChoiceOverload, UXPrincipleProgressiveDisclosure, UXPrincipleHierarchy,
	UXPrincipleGrouping, UXPrinciplePlacement, UXPrincipleContentFirst, UXPrincipleConsistency,
	UXPrincipleConservation, UXPrincipleMinimalism, UXPrincipleTargets, UXPrincipleAccessibility,
	UXPrincipleEmptyStates,
}}

// UXPrinciples returns every principle in the template's order.
func UXPrinciples() []UXPrinciple { return uxPrincipleEnum.all() }

// Valid reports whether p is one of the declared principles.
func (p UXPrinciple) Valid() bool { return uxPrincipleEnum.valid(p) }

// UXSeverity is how much a finding matters.
type UXSeverity string

// The severities.
const (
	UXMajor UXSeverity = "major"
	UXMinor UXSeverity = "minor"
)

var uxSeverityEnum = enum[UXSeverity]{kind: "UX severity", values: []UXSeverity{UXMajor, UXMinor}}

// Valid reports whether s is one of the declared severities.
func (s UXSeverity) Valid() bool { return uxSeverityEnum.valid(s) }

// UXScreen is one screen the steward looked at.
type UXScreen struct {
	// ID is the screen's kebab-case name; findings and screenshot file
	// names refer to it.
	ID string `json:"id"`
	// Title is what a person would call the screen.
	Title string `json:"title"`
	// Flow is the journey of the flows files it was reached on.
	Flow string `json:"flow"`
	// URL is its path on the served app.
	URL string `json:"url"`
	// Purpose is the one sentence saying what a person comes here to do.
	Purpose string `json:"purpose"`
	// VisibleActions counts the actions visible before any menu is opened.
	VisibleActions int `json:"visible_actions"`
	// Assessment is the steward's verdict on the screen's load.
	Assessment UXAssessment `json:"assessment"`
	// Screenshots are file names in the audit's shots directory.
	Screenshots []string `json:"screenshots"`
}

// UXFinding is one problem on one screen.
type UXFinding struct {
	// ID is the finding's name inside this audit ("F1"); beads cite it.
	ID string `json:"id"`
	// Screen is the UXScreen.ID it was seen on.
	Screen string `json:"screen"`
	// Principle is the principle it breaks.
	Principle UXPrinciple `json:"principle"`
	// Severity is major or minor.
	Severity UXSeverity `json:"severity"`
	// Evidence says what was seen, in the steward's words.
	Evidence string `json:"evidence"`
	// Screenshots are the file names that show it.
	Screenshots []string `json:"screenshots"`
}

// UXPreserve is one capability a steward bead must keep reachable: where it
// is now and where it will be after the change (the depth rule).
type UXPreserve struct {
	// Capability is what a person can do.
	Capability string `json:"capability"`
	// Now is where they do it today.
	Now string `json:"now"`
	// After is where they will do it once the bead has shipped.
	After string `json:"after"`
}

// UXAuditBead is one bead the steward proposes. It is a plan bead whose
// acceptance criteria are a list, plus the findings it answers and the
// capabilities it must preserve.
type UXAuditBead struct {
	// Key, Title, Description, Type, Priority, Size and Deps mean what
	// they mean on a PlanBead.
	Key         string   `json:"key"`
	Title       string   `json:"title"`
	Description string   `json:"description,omitempty"`
	Type        BeadType `json:"type,omitempty"`
	Priority    Priority `json:"priority"`
	Size        Size     `json:"size,omitempty"`
	Deps        []string `json:"deps,omitempty"`
	// Acceptance are the criteria the steward wrote, one per entry. sc
	// appends two of its own before the bead is filed.
	Acceptance []string `json:"acceptance"`
	// Findings are the UXFinding.IDs the bead answers; at least one.
	Findings []string `json:"findings"`
	// Preserves lists what must stay reachable; at least one.
	Preserves []UXPreserve `json:"preserves"`
}

// UnmarshalJSON gives a bead that names no priority the default one, as a
// plan bead does.
func (b *UXAuditBead) UnmarshalJSON(data []byte) error {
	type plain UXAuditBead // no methods, so the default decoder is used
	v := plain{Priority: PriorityDefault}
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	*b = UXAuditBead(v)
	return nil
}

// UXRule is one placement rule: for one surface, where new controls go and
// what stays visible. An audit returns the complete replacement set.
type UXRule struct {
	// Surface names the screen or component the rule is about.
	Surface string `json:"surface"`
	// Rule is the rule itself.
	Rule string `json:"rule"`
}

// UXAudit is the steward's report on one walk through the product.
type UXAudit struct {
	// Commit is the commit the steward says it audited.
	Commit string `json:"commit"`
	// Summary is the audit in a few sentences.
	Summary string `json:"summary"`
	// Screens are the screens it looked at; at least one.
	Screens []UXScreen `json:"screens"`
	// Findings are the problems it saw; may be empty.
	Findings []UXFinding `json:"findings"`
	// Beads are the changes it proposes, most valuable first; may be empty.
	Beads []UXAuditBead `json:"beads"`
	// Rules is the complete replacement set of placement rules.
	Rules []UXRule `json:"rules"`
}

// Finding returns the finding named id.
func (a UXAudit) Finding(id string) (UXFinding, bool) {
	for _, f := range a.Findings {
		if f.ID == id {
			return f, true
		}
	}
	return UXFinding{}, false
}

// Screen returns the screen named id.
func (a UXAudit) Screen(id string) (UXScreen, bool) {
	for _, s := range a.Screens {
		if s.ID == id {
			return s, true
		}
	}
	return UXScreen{}, false
}

// ScreenshotNames returns every screenshot file name the audit cites, on
// its screens and then on its findings, each once, in that order.
func (a UXAudit) ScreenshotNames() []string {
	seen := map[string]bool{}
	var out []string
	add := func(names []string) {
		for _, n := range names {
			if !seen[n] {
				seen[n] = true
				out = append(out, n)
			}
		}
	}
	for _, s := range a.Screens {
		add(s.Screenshots)
	}
	for _, f := range a.Findings {
		add(f.Screenshots)
	}
	return out
}

// AcceptanceText renders a list of acceptance criteria as the one text a
// bead carries: one criterion per line, each a list item. Blank entries are
// dropped.
func AcceptanceText(criteria []string) string {
	var b strings.Builder
	for _, c := range criteria {
		c = strings.TrimSpace(c)
		if c == "" {
			continue
		}
		if b.Len() > 0 {
			b.WriteByte('\n')
		}
		b.WriteString("- " + c)
	}
	return b.String()
}
