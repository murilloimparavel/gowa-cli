package privacy

import "testing"

func TestParseLevel(t *testing.T) {
	tests := []struct {
		input string
		want  Level
		ok    bool
	}{
		{"full", LevelFull, true},
		{"Full", LevelFull, true},
		{"FULL", LevelFull, true},
		{"read", LevelRead, true},
		{"none", LevelNone, true},
		{"invalid", "", false},
		{"", "", false},
	}
	for _, tt := range tests {
		got, ok := ParseLevel(tt.input)
		if got != tt.want || ok != tt.ok {
			t.Errorf("ParseLevel(%q) = (%q, %v), want (%q, %v)", tt.input, got, ok, tt.want, tt.ok)
		}
	}
}

func TestResolve(t *testing.T) {
	engine := NewConstraintEngine("full", []Constraint{
		{Pattern: "5511999999999@s.whatsapp.net", Level: "none"},
		{Pattern: "5511*", Level: "read"},
		{Pattern: "*@g.us", Level: "read"},
		{Pattern: "*", Level: "full"},
	})

	tests := []struct {
		jid  string
		want Level
	}{
		// Exact match → none
		{"5511999999999@s.whatsapp.net", LevelNone},
		// Prefix match → read
		{"5511888888888@s.whatsapp.net", LevelRead},
		// Group wildcard → read
		{"120363012345678901@g.us", LevelRead},
		// Default → full
		{"5521999999999@s.whatsapp.net", LevelFull},
	}
	for _, tt := range tests {
		got := engine.Resolve(tt.jid)
		if got != tt.want {
			t.Errorf("Resolve(%q) = %q, want %q", tt.jid, got, tt.want)
		}
	}
}

func TestAllowReadWrite(t *testing.T) {
	engine := NewConstraintEngine("full", []Constraint{
		{Pattern: "blocked@s.whatsapp.net", Level: "none"},
		{Pattern: "readonly@s.whatsapp.net", Level: "read"},
	})

	if engine.AllowRead("blocked@s.whatsapp.net") {
		t.Error("none-level JID should not allow read")
	}
	if engine.AllowWrite("blocked@s.whatsapp.net") {
		t.Error("none-level JID should not allow write")
	}

	if !engine.AllowRead("readonly@s.whatsapp.net") {
		t.Error("read-level JID should allow read")
	}
	if engine.AllowWrite("readonly@s.whatsapp.net") {
		t.Error("read-level JID should not allow write")
	}

	if !engine.AllowRead("other@s.whatsapp.net") {
		t.Error("full-level JID should allow read")
	}
	if !engine.AllowWrite("other@s.whatsapp.net") {
		t.Error("full-level JID should allow write")
	}
}

func TestDefaultLevel(t *testing.T) {
	engine := NewConstraintEngine("none", nil)
	if engine.Resolve("anything@s.whatsapp.net") != LevelNone {
		t.Error("expected none default")
	}

	engine2 := NewConstraintEngine("invalid", nil)
	if engine2.Resolve("anything@s.whatsapp.net") != LevelFull {
		t.Error("expected full fallback for invalid default")
	}
}

func TestSpecificityOrder(t *testing.T) {
	// Prefix match "5511*" should win over wildcard "*"
	engine := NewConstraintEngine("full", []Constraint{
		{Pattern: "*", Level: "none"},
		{Pattern: "5511*", Level: "read"},
	})

	if engine.Resolve("5511999999999@s.whatsapp.net") != LevelRead {
		t.Error("prefix should win over wildcard")
	}
	if engine.Resolve("5521999999999@s.whatsapp.net") != LevelNone {
		t.Error("non-matching should fall to wildcard")
	}
}

func TestSuffixMatch(t *testing.T) {
	engine := NewConstraintEngine("full", []Constraint{
		{Pattern: "*@g.us", Level: "none"},
	})

	if engine.Resolve("120363012345678901@g.us") != LevelNone {
		t.Error("group JID should match *@g.us")
	}
	if engine.Resolve("5511999999999@s.whatsapp.net") != LevelFull {
		t.Error("non-group JID should use default")
	}
}
