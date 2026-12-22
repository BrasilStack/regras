package regras

import (
	"encoding/json"
	"errors"
	"testing"
	"time"
)

func fixture(id string, from, to string) Rule {
	start, _ := time.Parse(time.RFC3339, from)
	end, _ := time.Parse(time.RFC3339, to)
	return Rule{ID: id, Version: "1.0", Jurisdiction: Jurisdiction{Country: "BR", Level: "federal"}, ValidFrom: start, ValidTo: &end, Status: "rascunho",
		Evidence: []Evidence{{ID: "sintetica-001", URL: "https://example.invalid/synthetic", Jurisdiction: Jurisdiction{Country: "BR", Level: "federal"}, SourceType: "other", Title: "Evidência fictícia", QueriedAt: "2026-01-01T00:00:00Z", EffectivePeriod: EffectivePeriod{Status: "not-applicable"}, LicenseStatus: "not-applicable", VerificationStatus: "unverified", Synthetic: true}},
		When:     Expr{Op: "gte", Path: "valor", Value: json.Number("10.00")}}
}

func TestEvaluateBoundariesAndEvidence(t *testing.T) {
	r := fixture("r-1", "2026-01-01T00:00:00Z", "2027-01-01T00:00:00Z")
	input := map[string]any{"valor": json.Number("10.01")}
	for _, tc := range []struct {
		at   string
		want bool
	}{{"2026-01-01T00:00:00Z", true}, {"2026-12-31T23:59:59Z", true}, {"2027-01-01T00:00:00Z", false}} {
		at, _ := time.Parse(time.RFC3339, tc.at)
		d, err := Evaluate("req-1", []Rule{r}, r.Jurisdiction, at, input)
		if tc.want {
			if err != nil || !d.Matched || d.RuleID != "r-1" || len(d.Evidence) != 1 || len(d.Explanation) != 1 {
				t.Fatalf("unexpected decision: %#v, %v", d, err)
			}
		} else if !errors.Is(err, ErrNoRule) {
			t.Fatalf("expected no active rule, got %v", err)
		}
	}
}

func TestEvaluateRejectsJurisdictionMismatch(t *testing.T) {
	r := fixture("r-1", "2026-01-01T00:00:00Z", "2027-01-01T00:00:00Z")
	at := r.ValidFrom
	j := r.Jurisdiction
	j.Level = "municipal"
	if _, err := Evaluate("req", []Rule{r}, j, at, map[string]any{}); !errors.Is(err, ErrNoRule) {
		t.Fatalf("expected no rule, got %v", err)
	}
}

func TestOpenEndedPeriod(t *testing.T) {
	r := fixture("r-1", "2026-01-01T00:00:00Z", "2027-01-01T00:00:00Z")
	r.ValidTo = nil
	at := time.Date(2099, 1, 1, 0, 0, 0, 0, time.UTC)
	if _, err := Evaluate("req", []Rule{r}, r.Jurisdiction, at, map[string]any{"valor": json.Number("1")}); err != nil {
		t.Fatalf("open-ended period rejected: %v", err)
	}
}

func TestEvaluateConflictIsExplicitAndStable(t *testing.T) {
	a := fixture("z-rule", "2026-01-01T00:00:00Z", "2027-01-01T00:00:00Z")
	b := a
	b.ID = "a-rule"
	_, err := Evaluate("req", []Rule{a, b}, a.Jurisdiction, a.ValidFrom, map[string]any{})
	var ruleErr *Error
	if !errors.As(err, &ruleErr) || ruleErr.Code != "RULE_CONFLICT" || len(ruleErr.RuleIDs) != 2 || ruleErr.RuleIDs[0] != "a-rule" {
		t.Fatalf("unexpected conflict: %#v", err)
	}
}

func TestExactDecimalAndNoUnknownOperators(t *testing.T) {
	r := fixture("r-1", "2026-01-01T00:00:00Z", "2027-01-01T00:00:00Z")
	at := r.ValidFrom
	d, err := Evaluate("req", []Rule{r}, r.Jurisdiction, at, map[string]any{"valor": json.Number("10.00")})
	if err != nil || !d.Matched {
		t.Fatalf("decimal compare: %#v %v", d, err)
	}
	r.When.Op = "exec"
	if _, err = Evaluate("req", []Rule{r}, r.Jurisdiction, at, map[string]any{}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("unknown operator accepted: %v", err)
	}
}

func TestFloatInputIsRejected(t *testing.T) {
	r := fixture("r-1", "2026-01-01T00:00:00Z", "2027-01-01T00:00:00Z")
	if _, err := Evaluate("req", []Rule{r}, r.Jurisdiction, r.ValidFrom, map[string]any{"valor": 10.0}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("float input accepted: %v", err)
	}
}

func TestDifferentScalarTypesAreRejected(t *testing.T) {
	r := fixture("r-1", "2026-01-01T00:00:00Z", "2027-01-01T00:00:00Z")
	r.When.Value = "10.00"
	if _, err := Evaluate("req", []Rule{r}, r.Jurisdiction, r.ValidFrom, map[string]any{"valor": json.Number("10.00")}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("mixed scalar types accepted: %v", err)
	}
}

func TestAndNotAndMissingPath(t *testing.T) {
	r := fixture("r-1", "2026-01-01T00:00:00Z", "2027-01-01T00:00:00Z")
	condition := Expr{Op: "and", Args: []Expr{{Op: "exists", Path: "ativo"}, {Op: "not", Arg: &Expr{Op: "eq", Path: "ativo", Value: false}}}}
	r.When = condition
	at := r.ValidFrom
	d, err := Evaluate("req", []Rule{r}, r.Jurisdiction, at, map[string]any{"ativo": true})
	if err != nil || !d.Matched || len(d.Explanation) != 2 {
		t.Fatalf("and/not: %#v %v", d, err)
	}
	d, err = Evaluate("req", []Rule{r}, r.Jurisdiction, at, map[string]any{})
	if err != nil || d.Matched {
		t.Fatalf("missing path: %#v %v", d, err)
	}
}
