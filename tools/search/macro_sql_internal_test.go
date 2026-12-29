package search

import (
	"testing"
	"time"

	"github.com/ganigeorgiev/fexpr"
	"github.com/pocketbase/dbx"
	"github.com/spf13/cast"
)

// macroSQLResolver is a resolver of stored expressions.
type macroSQLResolver struct {
	*SimpleFieldResolver
}

func (r macroSQLResolver) UseMacroSQL() bool {
	return true
}

// TestMacroSQLValues checks that the SQL expressions of the macros return the
// same values as the Go macros.
func TestMacroSQLValues(t *testing.T) {
	db, cleanup, err := OpenTestPgDB()
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()

	originalTimeNow := timeNow
	defer func() { timeNow = originalTimeNow }()

	dates := []time.Time{
		time.Date(2023, 2, 3, 4, 5, 6, 7, time.UTC),
		time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC),              // Sunday, start of the year
		time.Date(2023, 12, 31, 23, 59, 59, 999999000, time.UTC), // the fractions are truncated
		time.Date(2024, 2, 29, 12, 30, 59, 500600000, time.UTC),  // leap day
		time.Date(2024, 3, 1, 0, 0, 0, 1000000, time.UTC),
		time.Date(2026, 1, 31, 23, 0, 0, 0, time.UTC), // the next month is shorter
		time.Date(2026, 8, 8, 9, 8, 7, 0, time.UTC),   // Saturday
	}

	for _, date := range dates {
		timeNow = func() time.Time { return date }

		for name, macroFunc := range identifierMacros {
			value, err := macroFunc()
			if err != nil {
				t.Fatal(err)
			}

			m, ok := macroSQL(name, "'"+date.Format("2006-01-02 15:04:05.000000")+"'::timestamp")
			if !ok {
				t.Fatalf("Missing SQL expression of %s", name)
			}

			var result string
			if err := db.NewQuery("SELECT " + m.SQL()).Row(&result); err != nil {
				t.Fatalf("[%s] %v", name, err)
			}

			if expected := cast.ToString(value); result != expected {
				t.Errorf("[%s %s] Expected %q, got %q", date, name, expected, result)
			}

			if _, isInt := value.(int); isInt != m.number {
				t.Errorf("[%s] Expected number %v, got %v", name, isInt, m.number)
			}
		}
	}
}

// The regular expressions must keep the bound macro values.
func TestMacroSQLOnlyForStoredExpressions(t *testing.T) {
	token := fexpr.Token{Type: fexpr.TokenIdentifier, Literal: "@now"}
	simple := NewSimpleFieldResolver("test")

	for name, s := range map[string]struct {
		resolver FieldResolver
		expected bool
	}{
		"regular": {simple, false},
		"stored":  {macroSQLResolver{simple}, true},
	} {
		result, err := resolveToken(token, s.resolver)
		if err != nil {
			t.Fatal(err)
		}
		if v := isMacroSQL(result); v != s.expected {
			t.Errorf("[%s] Expected isMacroSQL %v, got %v", name, s.expected, v)
		}
	}
}

// The macros don't have a Go value, so they must not be handled as an empty
// text (an empty LIKE pattern or text search matches everything).
func TestMacroSQLNotEmpty(t *testing.T) {
	result, err := resolveToken(
		fexpr.Token{Type: fexpr.TokenIdentifier, Literal: "@year"},
		macroSQLResolver{NewSimpleFieldResolver("test")},
	)
	if err != nil {
		t.Fatal(err)
	}

	if hasEmptyParamValue(result) {
		t.Error("Expected a non-empty macro param")
	}

	for _, v := range wrapLikeParams(result.Params) {
		m, ok := v.(MacroSQL)
		if !ok {
			t.Fatalf("Expected a MacroSQL LIKE pattern, got %T", v)
		}
		if expected := "'%' || (extract(year FROM " + macroSQLNow + "))::int::text || '%'"; m.SQL() != expected {
			t.Errorf("Expected the LIKE pattern %q, got %q", expected, m.SQL())
		}
	}

	expr, err := buildTextSearchExpr(
		&ResolverResult{Identifier: "content", Type: ValueTypeTextSearch},
		fexpr.SignLike,
		result,
	)
	if err != nil {
		t.Fatal(err)
	}
	if sql := expr.Build(nil, dbx.Params{}); sql == "TRUE" {
		t.Error("Expected a text search expression, got TRUE")
	}
}
