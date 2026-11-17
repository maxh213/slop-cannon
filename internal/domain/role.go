package domain

// Role is the kind of agent: the product owner plans, engineers implement,
// testers review, and the UX steward looks at the running product.
type Role string

// The three agent roles of the README's "ammo breakdown", and the UX steward.
const (
	// RolePO is the product owner / business analyst: researches the repo,
	// writes the plan, arbitrates disputes and handles escalations.
	RolePO Role = "po"
	// RoleEngineer implements a bead in its own worktree and answers feedback.
	RoleEngineer Role = "engineer"
	// RoleTester reviews an engineer's work through one Lens.
	RoleTester Role = "tester"
	// RoleSteward is the UX steward: it uses the running product in a
	// browser and judges whole screens, not single changes. It is named
	// "steward" because "ux" is already a Lens.
	RoleSteward Role = "steward"
)

var roleEnum = enum[Role]{kind: "role", values: []Role{RolePO, RoleEngineer, RoleTester, RoleSteward}}

// Roles returns every valid Role in declaration order.
func Roles() []Role { return roleEnum.all() }

// ParseRole parses a role name leniently (case, whitespace and hyphens are
// ignored). It returns an error wrapping ErrUnknownValue for anything else,
// including the empty string.
func ParseRole(s string) (Role, error) { return roleEnum.parse(s) }

// String returns the canonical name.
func (r Role) String() string { return string(r) }

// Valid reports whether r is one of the declared roles.
func (r Role) Valid() bool { return roleEnum.valid(r) }

// MarshalText implements encoding.TextMarshaler.
func (r Role) MarshalText() ([]byte, error) { return roleEnum.marshal(r) }

// UnmarshalText implements encoding.TextUnmarshaler.
func (r *Role) UnmarshalText(b []byte) error {
	v, err := roleEnum.unmarshal(b)
	if err != nil {
		return err
	}
	*r = v
	return nil
}

// Lens is the perspective a tester reviews from. Ideally every engineer's
// work is reviewed by one tester per lens.
type Lens string

// The three reviewer lenses, and the UX steward's visual one.
const (
	// LensUX reviews behaviour, usability, CLI/UI ergonomics and error messages.
	LensUX Lens = "ux"
	// LensQA reviews correctness, edge cases and regressions; runs the suite
	// and reproduces bugs.
	LensQA Lens = "qa"
	// LensTest reviews test coverage and quality and may propose test code.
	LensTest Lens = "test"
	// LensVisual is the UX steward following a user-facing change's visual
	// demo in the running app. It is never a tester's lens: sc adds it to
	// the review of a bead whose diff touches steward.ui_paths, and the
	// steward, not a tester, gives its verdict.
	LensVisual Lens = "visual"
)

var lensEnum = enum[Lens]{kind: "lens", values: []Lens{LensUX, LensQA, LensTest, LensVisual}}

// testerLenses are the lenses a tester can be given, in declaration order.
var testerLenses = []Lens{LensUX, LensQA, LensTest}

// Lenses returns the lenses a tester can be given, in declaration order:
// ux, qa and test. It is what sizes the D-05 review width and what a
// bead's testers are picked from, so it never includes [LensVisual].
func Lenses() []Lens { return append([]Lens(nil), testerLenses...) }

// AllLenses returns every valid Lens in declaration order: the tester
// lenses, then [LensVisual].
func AllLenses() []Lens { return lensEnum.all() }

// Tester reports whether a tester may be given l: one of [Lenses].
func (l Lens) Tester() bool {
	for _, t := range testerLenses {
		if t == l {
			return true
		}
	}
	return false
}

// ParseLens parses a lens name leniently; see ParseRole for the rules.
func ParseLens(s string) (Lens, error) { return lensEnum.parse(s) }

// String returns the canonical name.
func (l Lens) String() string { return string(l) }

// Valid reports whether l is one of the declared lenses.
func (l Lens) Valid() bool { return lensEnum.valid(l) }

// MarshalText implements encoding.TextMarshaler.
func (l Lens) MarshalText() ([]byte, error) { return lensEnum.marshal(l) }

// UnmarshalText implements encoding.TextUnmarshaler.
func (l *Lens) UnmarshalText(b []byte) error {
	v, err := lensEnum.unmarshal(b)
	if err != nil {
		return err
	}
	*l = v
	return nil
}
