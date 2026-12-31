package orm

import "gorm.io/gorm/clause"

// Eq builds a typed parameterized equality predicate (DA-2, DA-3).
func Eq(col string, val any) clause.Expression {
	return clause.Eq{Column: clause.Column{Name: col}, Value: val}
}

// Neq builds a typed parameterized inequality predicate.
func Neq(col string, val any) clause.Expression {
	return clause.Neq{Column: clause.Column{Name: col}, Value: val}
}

// Lt builds a typed parameterized less-than predicate.
func Lt(col string, val any) clause.Expression {
	return clause.Lt{Column: clause.Column{Name: col}, Value: val}
}

// Lte builds a typed parameterized less-than-or-equal predicate.
func Lte(col string, val any) clause.Expression {
	return clause.Lte{Column: clause.Column{Name: col}, Value: val}
}

// Gt builds a typed parameterized greater-than predicate.
func Gt(col string, val any) clause.Expression {
	return clause.Gt{Column: clause.Column{Name: col}, Value: val}
}

// Gte builds a typed parameterized greater-than-or-equal predicate.
func Gte(col string, val any) clause.Expression {
	return clause.Gte{Column: clause.Column{Name: col}, Value: val}
}

// IN builds a typed parameterized IN predicate.
func IN(col string, vals ...any) clause.Expression {
	return clause.IN{Column: clause.Column{Name: col}, Values: vals}
}

// OrderAsc builds an ascending ORDER BY clause for cols.
func OrderAsc(cols ...string) clause.OrderBy {
	out := make([]clause.OrderByColumn, 0, len(cols))
	for _, c := range cols {
		out = append(out, clause.OrderByColumn{Column: clause.Column{Name: c}, Desc: false})
	}
	return clause.OrderBy{Columns: out}
}

// OrderDesc builds a descending ORDER BY clause for cols.
func OrderDesc(cols ...string) clause.OrderBy {
	out := make([]clause.OrderByColumn, 0, len(cols))
	for _, c := range cols {
		out = append(out, clause.OrderByColumn{Column: clause.Column{Name: c}, Desc: true})
	}
	return clause.OrderBy{Columns: out}
}

// Upsert builds an ON CONFLICT (...) DO UPDATE SET ... clause.
func Upsert(conflictCols []string, updateCols []string) clause.OnConflict {
	cols := make([]clause.Column, 0, len(conflictCols))
	for _, c := range conflictCols {
		cols = append(cols, clause.Column{Name: c})
	}
	return clause.OnConflict{
		Columns:   cols,
		DoUpdates: clause.AssignmentColumns(updateCols),
	}
}
