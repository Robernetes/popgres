package search

import (
	"fmt"

	"github.com/ganigeorgiev/fexpr"
)

// popgres: the time macros as SQL expressions.
//
// By default the time macros (@now, @todayStart, etc.) are resolved to their current
// value. This can't be used for the expressions stored in the database (the RLS
// policies), because the value would never change after that.

// MacroSQLResolver is an optional [FieldResolver] interface for the expressions
// that are stored in the database (eg. the RLS policies).
//
// The params of the time macros of the expressions built with such resolver
// are [MacroSQL] values and the caller must inline their SQL.
type MacroSQLResolver interface {
	FieldResolver

	// UseMacroSQL reports whether to resolve the time macros to [MacroSQL] params.
	UseMacroSQL() bool
}

// MacroSQL is the param value of a time macro that must be evaluated by Postgres
// on each query. It can't be used as a bound param.
type MacroSQL struct {
	sql    string
	number bool
}

// SQL returns the text SQL expression of the macro. Its value is
// the same as the text representation of the regular macro value.
func (m MacroSQL) SQL() string {
	return m.sql
}

// macroSQLNow is the current UTC time of the macro expressions.
//
// statement_timestamp() is used because now() doesn't change inside of a transaction
// and clock_timestamp() is volatile (it can't be used for an index scan).
const macroSQLNow = "(statement_timestamp() AT TIME ZONE 'UTC')"

// macroSQL returns the SQL equivalent of the identifierMacros item with the
// same name, for the provided UTC "timestamp without time zone" SQL expression.
func macroSQL(name string, now string) (MacroSQL, bool) {
	number := func(expr string) (MacroSQL, bool) {
		return MacroSQL{sql: "(" + expr + ")::int::text", number: true}, true
	}

	date := func(expr string) (MacroSQL, bool) {
		// the same format as types.DefaultDateLayout
		return MacroSQL{sql: "to_char(" + expr + `, 'YYYY-MM-DD HH24:MI:SS.MS"Z"')`}, true
	}

	startOf := func(unit string) (MacroSQL, bool) {
		return date("date_trunc('" + unit + "', " + now + ")")
	}

	endOf := func(unit string) (MacroSQL, bool) {
		return date("date_trunc('" + unit + "', " + now + ") + interval '1 " + unit + "' - interval '1 millisecond'")
	}

	switch name {
	case "@now":
		return date(now)
	case "@yesterday":
		return date(now + " - interval '1 day'")
	case "@tomorrow":
		return date(now + " + interval '1 day'")
	case "@second":
		// the seconds have a fractional part
		return number("trunc(extract(second FROM " + now + "))")
	case "@minute":
		return number("extract(minute FROM " + now + ")")
	case "@hour":
		return number("extract(hour FROM " + now + ")")
	case "@day":
		return number("extract(day FROM " + now + ")")
	case "@month":
		return number("extract(month FROM " + now + ")")
	case "@weekday":
		return number("extract(dow FROM " + now + ")")
	case "@year":
		return number("extract(year FROM " + now + ")")
	case "@todayStart":
		return startOf("day")
	case "@todayEnd":
		return endOf("day")
	case "@monthStart":
		return startOf("month")
	case "@monthEnd":
		return endOf("month")
	case "@yearStart":
		return startOf("year")
	case "@yearEnd":
		return endOf("year")
	}

	return MacroSQL{}, false
}

// resolveMacroValue returns the param value of the provided time macro.
func resolveMacroValue(token fexpr.Token, macroFunc func() (any, error), fieldResolver FieldResolver) (any, error) {
	if r, ok := fieldResolver.(MacroSQLResolver); ok && r.UseMacroSQL() {
		m, ok := macroSQL(token.Literal, macroSQLNow)
		if !ok {
			return nil, fmt.Errorf("the macro %s doesn't have a SQL expression", token.Literal)
		}
		return m, nil
	}

	return macroFunc()
}

// isMacroSQL reports whether the result is a single [MacroSQL] param.
func isMacroSQL(result *ResolverResult) bool {
	if !isPlainParam(result) {
		return false
	}

	_, ok := plainParamValue(result).(MacroSQL)

	return ok
}

// wrapLikeMacro returns the "contains" LIKE pattern of the macro value
// (the macro values don't have characters that must be escaped).
func wrapLikeMacro(m MacroSQL) MacroSQL {
	return MacroSQL{sql: "'%' || " + m.sql + " || '%'"}
}
