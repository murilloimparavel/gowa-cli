package privacy

import (
	"sort"
	"strings"
)

// Level represents the access level for a JID.
type Level string

const (
	LevelFull Level = "full"
	LevelRead Level = "read"
	LevelNone Level = "none"
)

// ParseLevel converts a string to a Level, returning false if invalid.
func ParseLevel(s string) (Level, bool) {
	switch strings.ToLower(s) {
	case "full":
		return LevelFull, true
	case "read":
		return LevelRead, true
	case "none":
		return LevelNone, true
	default:
		return "", false
	}
}

// Constraint maps a JID pattern to an access level.
type Constraint struct {
	Pattern string `json:"pattern" yaml:"pattern" mapstructure:"pattern"`
	Level   string `json:"level" yaml:"level" mapstructure:"level"`
}

// ConstraintEngine resolves per-JID access levels from a list of constraints.
// Match order: exact JID > prefix > wildcard group (*@g.us) > default (*).
type ConstraintEngine struct {
	constraints []Constraint
	defaultLvl  Level
}

// NewConstraintEngine creates an engine with the given default level and constraints.
func NewConstraintEngine(defaultLevel string, constraints []Constraint) *ConstraintEngine {
	lvl, ok := ParseLevel(defaultLevel)
	if !ok {
		lvl = LevelFull
	}

	// Sort constraints by specificity: exact (no wildcards) first, then by length descending
	sorted := make([]Constraint, len(constraints))
	copy(sorted, constraints)
	sort.SliceStable(sorted, func(i, j int) bool {
		return specificity(sorted[i].Pattern) > specificity(sorted[j].Pattern)
	})

	return &ConstraintEngine{
		constraints: sorted,
		defaultLvl:  lvl,
	}
}

// Resolve returns the effective access level for a JID.
func (e *ConstraintEngine) Resolve(jid string) Level {
	for _, c := range e.constraints {
		if matchPattern(c.Pattern, jid) {
			lvl, ok := ParseLevel(c.Level)
			if ok {
				return lvl
			}
		}
	}
	return e.defaultLvl
}

// AllowRead returns true if the JID has read or full access.
func (e *ConstraintEngine) AllowRead(jid string) bool {
	lvl := e.Resolve(jid)
	return lvl == LevelFull || lvl == LevelRead
}

// AllowWrite returns true if the JID has full access.
func (e *ConstraintEngine) AllowWrite(jid string) bool {
	return e.Resolve(jid) == LevelFull
}

// Constraints returns the current constraint list.
func (e *ConstraintEngine) Constraints() []Constraint {
	return e.constraints
}

// DefaultLevel returns the default access level.
func (e *ConstraintEngine) DefaultLevel() Level {
	return e.defaultLvl
}

// matchPattern checks if a JID matches a constraint pattern.
// Patterns: exact match, prefix* (e.g., "5511*"), *@g.us (all groups), * (everything).
func matchPattern(pattern, jid string) bool {
	if pattern == jid {
		return true
	}
	if pattern == "*" {
		return true
	}
	if strings.HasPrefix(pattern, "*") && strings.HasSuffix(jid, pattern[1:]) {
		return true
	}
	if strings.HasSuffix(pattern, "*") && strings.HasPrefix(jid, pattern[:len(pattern)-1]) {
		return true
	}
	return false
}

// specificity returns a score for pattern sorting.
// Higher = more specific. Exact > prefix > suffix wildcard > universal.
func specificity(pattern string) int {
	if pattern == "*" {
		return 0
	}
	if strings.HasPrefix(pattern, "*") {
		// suffix match like *@g.us
		return 1
	}
	if strings.HasSuffix(pattern, "*") {
		// prefix match like 5511*
		return 2 + len(pattern)
	}
	// exact match
	return 100 + len(pattern)
}
