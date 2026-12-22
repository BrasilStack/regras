// Package regras avalia regras declarativas sintéticas sem executar código.
package regras

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"time"
)

const ContractVersion = "1.0"

type Evidence struct {
	ID                 string          `json:"id"`
	URL                string          `json:"url"`
	Jurisdiction       Jurisdiction    `json:"jurisdiction"`
	SourceType         string          `json:"sourceType"`
	Title              string          `json:"title"`
	QueriedAt          string          `json:"queriedAt"`
	Version            *string         `json:"version"`
	EffectivePeriod    EffectivePeriod `json:"effectivePeriod"`
	ArtifactSHA256     *string         `json:"artifactSha256"`
	LicenseStatus      string          `json:"licenseStatus"`
	VerificationStatus string          `json:"verificationStatus"`
	Synthetic          bool            `json:"synthetic"`
}

type Jurisdiction struct {
	Country     string  `json:"country"`
	Level       string  `json:"level"`
	Subdivision *string `json:"subdivision"`
}

type EffectivePeriod struct {
	From   *string `json:"from"`
	To     *string `json:"to"`
	Status string  `json:"status"`
}

type Rule struct {
	ID           string       `json:"id"`
	Version      string       `json:"version"`
	Jurisdiction Jurisdiction `json:"jurisdiction"`
	ValidFrom    time.Time    `json:"validFrom"`
	ValidTo      *time.Time   `json:"validTo"`
	Status       string       `json:"status"`
	Evidence     []Evidence   `json:"evidence"`
	When         Expr         `json:"when"`
}

// Expr is a closed JSON AST. Values are scalar JSON values; arrays and objects
// are only allowed for the and/or child expressions.
type Expr struct {
	Op    string `json:"op"`
	Path  string `json:"path,omitempty"`
	Value any    `json:"value,omitempty"`
	Args  []Expr `json:"args,omitempty"`
	Arg   *Expr  `json:"arg,omitempty"`
}

type Decision struct {
	ContractVersion string        `json:"contractVersion"`
	RequestID       string        `json:"requestId"`
	Status          string        `json:"status"`
	RuleID          string        `json:"ruleId"`
	RuleVersion     string        `json:"ruleVersion"`
	Jurisdiction    Jurisdiction  `json:"jurisdiction"`
	ValidFrom       time.Time     `json:"validFrom"`
	ValidTo         *time.Time    `json:"validTo"`
	Matched         bool          `json:"matched"`
	Explanation     []Explanation `json:"explanation"`
	Evidence        []Evidence    `json:"evidence"`
}

type Explanation struct {
	Expression string `json:"expression"`
	Matched    bool   `json:"matched"`
}

type Error struct {
	Code    string
	Message string
	RuleIDs []string
}

func (e *Error) Error() string { return e.Code + ": " + e.Message }

var (
	ErrNoRule  = errors.New("RULE_NOT_FOUND: nenhuma regra ativa corresponde à jurisdição e instante")
	ErrInvalid = errors.New("RULE_INVALID: regra, expressão ou entrada inválida")
)

// Evaluate valida as regras, seleciona exatamente uma por jurisdição e período,
// e avalia o predicado em dados JSON. Período é [início, fim).
func Evaluate(requestID string, rules []Rule, jurisdiction Jurisdiction, at time.Time, input map[string]any) (Decision, error) {
	if strings.TrimSpace(requestID) == "" || at.IsZero() || input == nil {
		return Decision{}, ErrInvalid
	}
	active := make([]Rule, 0, 1)
	for _, rule := range rules {
		if err := Validate(rule); err != nil {
			return Decision{}, err
		}
		if sameJurisdiction(rule.Jurisdiction, jurisdiction) && !at.Before(rule.ValidFrom) && (rule.ValidTo == nil || at.Before(*rule.ValidTo)) {
			active = append(active, rule)
		}
	}
	if len(active) == 0 {
		return Decision{}, ErrNoRule
	}
	if len(active) > 1 {
		ids := make([]string, len(active))
		for i, r := range active {
			ids[i] = r.ID
		}
		sort.Strings(ids)
		return Decision{}, &Error{Code: "RULE_CONFLICT", Message: "mais de uma regra ativa corresponde à jurisdição e instante", RuleIDs: ids}
	}
	r := active[0]
	matched, err := eval(r.When, input)
	if err != nil {
		return Decision{}, err
	}
	return Decision{ContractVersion: ContractVersion, RequestID: requestID, Status: "success", RuleID: r.ID, RuleVersion: r.Version,
		Jurisdiction: r.Jurisdiction, ValidFrom: r.ValidFrom, ValidTo: r.ValidTo, Matched: matched,
		Explanation: explain(r.When, input), Evidence: append([]Evidence(nil), r.Evidence...)}, nil
}

func Validate(r Rule) error {
	if r.ID == "" || r.Version == "" || r.Jurisdiction.Country == "" || r.Jurisdiction.Level == "" || r.ValidFrom.IsZero() || r.When.Op == "" || len(r.Evidence) == 0 {
		return ErrInvalid
	}
	if r.ValidTo != nil && !r.ValidFrom.Before(*r.ValidTo) {
		return ErrInvalid
	}
	if r.Status != "rascunho" && r.Status != "revisao_especialista" {
		return ErrInvalid
	}
	for _, e := range r.Evidence {
		if !validEvidence(e) {
			return ErrInvalid
		}
	}
	return validateExpr(r.When)
}

func validEvidence(e Evidence) bool {
	u, err := url.ParseRequestURI(e.URL)
	if err != nil || u.Scheme != "https" || u.Host == "" || e.ID == "" || e.Title == "" || e.QueriedAt == "" {
		return false
	}
	if _, err := time.Parse(time.RFC3339, e.QueriedAt); err != nil {
		return false
	}
	if e.Jurisdiction.Country == "" || e.Jurisdiction.Level == "" {
		return false
	}
	if e.SourceType != "legislation" && e.SourceType != "official-guidance" && e.SourceType != "technical-schema" && e.SourceType != "classification" && e.SourceType != "other" {
		return false
	}
	if e.LicenseStatus != "unreviewed" && e.LicenseStatus != "redistribution-allowed" && e.LicenseStatus != "redistribution-prohibited" && e.LicenseStatus != "unknown" && e.LicenseStatus != "not-applicable" {
		return false
	}
	if e.VerificationStatus != "unverified" && e.VerificationStatus != "verified" && e.VerificationStatus != "conflict" && e.VerificationStatus != "withdrawn" {
		return false
	}
	if e.EffectivePeriod.Status != "known" && e.EffectivePeriod.Status != "unknown" && e.EffectivePeriod.Status != "not-applicable" {
		return false
	}
	if e.ArtifactSHA256 != nil && !regexp.MustCompile(`^[a-f0-9]{64}$`).MatchString(*e.ArtifactSHA256) {
		return false
	}
	return true
}

func validateExpr(e Expr) error {
	switch e.Op {
	case "eq", "ne", "gt", "gte", "lt", "lte":
		if e.Path == "" || len(e.Args) != 0 || e.Arg != nil || !scalar(e.Value) {
			return ErrInvalid
		}
	case "exists":
		if e.Path == "" || len(e.Args) != 0 || e.Arg != nil || e.Value != nil {
			return ErrInvalid
		}
	case "and", "or":
		if len(e.Args) == 0 || e.Arg != nil || e.Path != "" || e.Value != nil {
			return ErrInvalid
		}
		for _, a := range e.Args {
			if err := validateExpr(a); err != nil {
				return err
			}
		}
	case "not":
		if e.Arg == nil || len(e.Args) != 0 || e.Path != "" || e.Value != nil {
			return ErrInvalid
		}
		return validateExpr(*e.Arg)
	default:
		return ErrInvalid
	}
	return nil
}

func scalar(v any) bool {
	switch v.(type) {
	case nil, string, bool, json.Number, int, int64:
		return true
	default:
		return false
	}
}
func sameJurisdiction(a, b Jurisdiction) bool {
	return a.Country == b.Country && a.Level == b.Level && ptr(a.Subdivision) == ptr(b.Subdivision)
}
func ptr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
func lookup(m map[string]any, path string) (any, bool) {
	var current any = m
	for _, p := range strings.Split(path, ".") {
		obj, ok := current.(map[string]any)
		if !ok {
			return nil, false
		}
		current, ok = obj[p]
		if !ok {
			return nil, false
		}
	}
	return current, true
}
func eval(e Expr, in map[string]any) (bool, error) {
	switch e.Op {
	case "and":
		for _, a := range e.Args {
			v, err := eval(a, in)
			if err != nil || !v {
				return v, err
			}
		}
		return true, nil
	case "or":
		for _, a := range e.Args {
			v, err := eval(a, in)
			if err != nil {
				return false, err
			}
			if v {
				return true, nil
			}
		}
		return false, nil
	case "not":
		v, err := eval(*e.Arg, in)
		return !v, err
	case "exists":
		_, ok := lookup(in, e.Path)
		return ok, nil
	}
	actual, ok := lookup(in, e.Path)
	if !ok {
		return false, nil
	}
	cmp, err := compare(actual, e.Value)
	if err != nil {
		return false, err
	}
	switch e.Op {
	case "eq":
		return cmp == 0, nil
	case "ne":
		return cmp != 0, nil
	case "gt":
		return cmp > 0, nil
	case "gte":
		return cmp >= 0, nil
	case "lt":
		return cmp < 0, nil
	case "lte":
		return cmp <= 0, nil
	}
	return false, ErrInvalid
}
func compare(a, b any) (int, error) {
	if ax, ok := number(a); ok {
		by, yes := number(b)
		if !yes {
			return 0, ErrInvalid
		}
		return ax.Cmp(by), nil
	}
	if x, ok := a.(string); ok {
		y, yes := b.(string)
		if !yes {
			return 0, ErrInvalid
		}
		return strings.Compare(x, y), nil
	}
	if x, ok := a.(bool); ok {
		y, yes := b.(bool)
		if !yes {
			return 0, ErrInvalid
		}
		if x == y {
			return 0, nil
		}
		if !x {
			return -1, nil
		}
		return 1, nil
	}
	if a == nil && b == nil {
		return 0, nil
	}
	return 0, ErrInvalid
}

func number(v any) (*big.Rat, bool) {
	switch x := v.(type) {
	case json.Number:
		return new(big.Rat).SetString(x.String())
	case int:
		return new(big.Rat).SetInt64(int64(x)), true
	case int64:
		return new(big.Rat).SetInt64(x), true
	default:
		return nil, false
	}
}
func render(e Expr) string {
	if e.Op == "not" {
		return "not(" + render(*e.Arg) + ")"
	}
	if e.Op == "and" || e.Op == "or" {
		p := make([]string, len(e.Args))
		for i, a := range e.Args {
			p[i] = render(a)
		}
		return e.Op + "(" + strings.Join(p, ", ") + ")"
	}
	if e.Op == "exists" {
		return "exists(" + e.Path + ")"
	}
	return fmt.Sprintf("%s(%s, %v)", e.Op, e.Path, e.Value)
}

func explain(e Expr, input map[string]any) []Explanation {
	if e.Op == "and" || e.Op == "or" {
		out := make([]Explanation, 0, len(e.Args))
		for _, child := range e.Args {
			out = append(out, explain(child, input)...)
		}
		return out
	}
	if e.Op == "not" {
		matched, _ := eval(e, input)
		return []Explanation{{Expression: render(e), Matched: matched}}
	}
	matched, _ := eval(e, input)
	return []Explanation{{Expression: render(e), Matched: matched}}
}
