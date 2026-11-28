// generated from spec: libaql.spec.md sha256:08d49efa6399d79816fb44ac8517bc733b4eb671e2db4cdbd33de7bd3f31e000
// tests by: claude-opus-5-5

package aqltest

import (
	"strings"
	"testing"

	aql "github.com/mge1512/aql/go/aql"
)

const (
	msgW05 = "one statement changes one record: the WHERE must start with id = '...'. Further conditions are joined with AND and have the form field = 'value'. To change several records, find their ids with the query tool and send one statement per record."
	msgW06 = "after WHERE id = '...', further conditions must have the form AND field = 'value'. For a field without a value write: AND field = ''"
	msgW11 = "NULL cannot be written. Leave the field out."
	msgS19 = "a subquery cannot contain another subquery. Send the inner one as its own statement first."
	msgS20 = "a subquery selects one field, in the form: field IN (SELECT field FROM entity WHERE ...)"
)

// The EXAMPLES of check-forms with the read set, and further cases of its
// rows.
func TestCheckFormsRead(t *testing.T) {
	runErrorCases(t, aql.ReadSet(), []errorCase{
		// EXAMPLE: like_pattern_above_the_limit (C09)
		{"like_pattern_above_the_limit", "SELECT id FROM tickets WHERE name LIKE '" + strings.Repeat("x", 201) + "'",
			"the pattern of LIKE has 201 characters, and a pattern has at most 200. Use a shorter pattern, or CONTAINS with a part of the text."},
		// EXAMPLE: aggregate_in_where (C04)
		{"aggregate_in_where", `SELECT status FROM tickets WHERE COUNT(*) > 5 GROUP BY status`,
			"COUNT( ) cannot stand in WHERE. Use it after GROUP BY, in the form: SELECT field, COUNT(*) FROM entity GROUP BY field HAVING COUNT(*) > 1"},
		// EXAMPLE: subquery_inside_a_subquery (C05)
		{"subquery_inside_a_subquery", `SELECT id FROM tickets WHERE project IN (SELECT id FROM projects WHERE owner IN (SELECT id FROM users WHERE team = 'x'))`,
			msgS19},
		// EXAMPLE: subquery_with_two_items (C06)
		{"subquery_with_two_items", `SELECT id FROM tickets WHERE project IN (SELECT id, name FROM projects)`,
			msgS20},
		// EXAMPLE: star_inside_sum (C01)
		{"star_inside_sum", `SELECT SUM(*) FROM tickets`,
			"cannot read the statement at position 12 (*) FROM tickets): expected a field inside SUM( )." + readTail},
		// EXAMPLE: limit_that_is_not_whole (C07)
		{"limit_that_is_not_whole", `SELECT * FROM tickets LIMIT 2.5`,
			"cannot read the statement at position 29 (2.5): expected a whole number after LIMIT." + readTail},
		// EXAMPLE: number_is_read_as_written (C07)
		{"number_is_read_as_written", `SELECT * FROM tickets LIMIT 10.0`,
			"cannot read the statement at position 29 (10.0): expected a whole number after LIMIT." + readTail},
		// EXAMPLE: count_of_a_number_is_read_as_written (C02)
		{"count_of_a_number_is_read_as_written", `SELECT COUNT(01) FROM tickets`,
			"cannot read the statement at position 14 (01) FROM tickets): expected a field or * inside COUNT( )." + readTail},
		// EXAMPLE: null_after_an_ordering_operator (C08)
		{"null_after_an_ordering_operator", `SELECT * FROM tickets WHERE priority > NULL`,
			"cannot read the statement at position 40 (NULL): expected a value in single quotes." + readTail},

		// Further cases.
		{"C01_lower_case_function", `SELECT max(*) FROM tickets`,
			"cannot read the statement at position 12 (*) FROM tickets): expected a field inside MAX( )." + readTail},
		{"C02_count_of_two", `SELECT COUNT(2) FROM tickets`,
			"cannot read the statement at position 14 (2) FROM tickets): expected a field or * inside COUNT( )." + readTail},
		{"C03_number_inside_avg", `SELECT AVG(2) FROM tickets`,
			"cannot read the statement at position 12 (2) FROM tickets): expected a field inside AVG( )." + readTail},
		{"C04_in_a_subquery", `SELECT id FROM tickets WHERE project IN (SELECT id FROM projects WHERE max(x) = 1)`,
			"MAX( ) cannot stand in WHERE. Use it after GROUP BY, in the form: SELECT field, COUNT(*) FROM entity GROUP BY field HAVING COUNT(*) > 1"},
		{"C04_comes_before_C01", `SELECT id FROM tickets WHERE SUM(*) > 1`,
			"SUM( ) cannot stand in WHERE. Use it after GROUP BY, in the form: SELECT field, COUNT(*) FROM entity GROUP BY field HAVING COUNT(*) > 1"},
		{"C06_star", `SELECT id FROM tickets WHERE project IN (SELECT * FROM projects)`, msgS20},
		{"C06_qualified_star", `SELECT id FROM tickets WHERE project IN (SELECT p.* FROM projects p)`, msgS20},
		{"C06_before_C05", `SELECT id FROM tickets WHERE a IN (SELECT b, c FROM projects WHERE d IN (SELECT e FROM users))`, msgS20},
		{"C07_minus_zero", `SELECT * FROM tickets LIMIT -0`,
			"cannot read the statement at position 29 (-0): expected a whole number after LIMIT." + readTail},
		{"C07_ten_digits", `SELECT * FROM tickets LIMIT 0000000001`,
			"cannot read the statement at position 29 (0000000001): expected a whole number after LIMIT." + readTail},
		{"C08_like_null", `SELECT * FROM tickets WHERE x LIKE NULL`,
			"cannot read the statement at position 36 (NULL): expected a value in single quotes." + readTail},
		{"C08_contains_null", `SELECT * FROM tickets WHERE x CONTAINS NULL`,
			"cannot read the statement at position 40 (NULL): expected a value in single quotes." + readTail},
		{"C08_between_null", `SELECT * FROM tickets WHERE x BETWEEN 1 AND NULL`,
			"cannot read the statement at position 45 (NULL): expected a value in single quotes." + readTail},
		{"C08_first_finding_wins", `SELECT * FROM tickets WHERE a < NULL AND b LIKE NULL`,
			"cannot read the statement at position 33 (NULL AND b LIKE NULL): expected a value in single quotes." + readTail},
	})
}

// Values on the limits of check-forms are accepted.
func TestCheckFormsBoundaries(t *testing.T) {
	accept(t, aql.ReadSet(), "SELECT id FROM tickets WHERE name LIKE '"+strings.Repeat("x", 200)+"'")
	accept(t, aql.ReadSet(), "SELECT id FROM tickets WHERE name NOT LIKE '"+strings.Repeat("ü", 200)+"'")
	expectShown(t, aql.ReadSet(), "SELECT * FROM tickets LIMIT 999999999", "SELECT * FROM tickets LIMIT 999999999")
	expectShown(t, aql.ReadSet(), "SELECT * FROM tickets LIMIT 0", "SELECT * FROM tickets LIMIT 0")
	expectShown(t, aql.ReadSet(), "SELECT COUNT(1) FROM tickets", "SELECT count(*) FROM tickets")
	// A call in HAVING is no finding; a call in ORDER BY neither.
	expectShown(t, aql.ReadSet(), "SELECT status FROM tickets GROUP BY status HAVING COUNT(*) > 5 ORDER BY count(*)",
		"SELECT status FROM tickets GROUP BY status HAVING count(*) > 5 ORDER BY count(*)")
	// NULL with = and != and inside IN is no finding.
	accept(t, aql.ReadSet(), "SELECT * FROM tickets WHERE a = NULL AND b != NULL AND c IN (NULL)")
	// A subquery with one field and its own WHERE is accepted.
	accept(t, aql.ReadSet(), "SELECT id FROM tickets WHERE p IN (SELECT DISTINCT id FROM projects WHERE a = 1 LIMIT 5)")
}

// The EXAMPLES of check-forms with the write set, and further cases.
func TestCheckFormsWrite(t *testing.T) {
	runErrorCases(t, aql.WriteSet(), []errorCase{
		// EXAMPLE: null_as_a_written_value (C10)
		{"null_as_a_written_value", `UPDATE tickets SET owner = NULL WHERE id = 'T-17'`, msgW11},
		// EXAMPLE: columns_and_values_differ (C11)
		{"columns_and_values_differ", `INSERT INTO tickets (name, priority) VALUES ('x')`,
			"2 fields but 1 values. Write one value for each field: INSERT INTO entity (field, ...) VALUES ('value', ...)"},
		// EXAMPLE: or_in_the_where_of_a_write_statement (C12)
		{"or_in_the_where_of_a_write_statement", `UPDATE tickets SET status = 'closed' WHERE id = 'T-17' OR id = 'T-18'`, msgW05},
		// EXAMPLE: other_comparison_in_a_guard (C13)
		{"other_comparison_in_a_guard", `UPDATE tickets SET status = 'closed' WHERE id = 'T-17' AND priority > 2`, msgW06},

		// Further cases.
		{"C10_insert", `INSERT INTO tickets (name) VALUES (NULL)`, msgW11},
		{"C11_before_C10", `INSERT INTO tickets (a, b) VALUES (NULL)`,
			"2 fields but 1 values. Write one value for each field: INSERT INTO entity (field, ...) VALUES ('value', ...)"},
		{"C11_more_values", `INSERT INTO tickets (a) VALUES (1, 2, 3)`,
			"1 fields but 3 values. Write one value for each field: INSERT INTO entity (field, ...) VALUES ('value', ...)"},
		{"C12_not", `DELETE FROM tickets WHERE id = 'T-17' AND NOT status = 'x'`, msgW05},
		{"C12_parenthesis", `UPDATE tickets SET a = 1 WHERE (id = 'x')`, msgW05},
		{"C13_is_null", `DELETE FROM tickets WHERE id = 'T-17' AND owner IS NULL`, msgW06},
		{"C13_null_value", `DELETE FROM tickets WHERE id = NULL`, msgW06},
		{"C13_first_token_wins", `UPDATE tickets SET a = 1 WHERE id IN ('x') OR b = 1`, msgW06},
		{"C12_first_token_wins", `UPDATE tickets SET a = 1 WHERE id = 'x' OR b IN ('y')`, msgW05},
		{"C13_like", `DELETE FROM tickets WHERE id LIKE 'x%'`, msgW06},
		{"C13_contains", `DELETE FROM tickets WHERE id CONTAINS 'x'`, msgW06},
		{"C13_between", `DELETE FROM tickets WHERE id BETWEEN 1 AND 2`, msgW06},
		{"C13_match", `DELETE FROM tickets WHERE id MATCH 'x'`, msgW06},
		{"C13_cmp", `DELETE FROM tickets WHERE id != 'x'`, msgW06},
	})
}

// A write statement with a guard of the form WORD = value, joined by AND.
func TestWriteGuards(t *testing.T) {
	expectShown(t, aql.WriteSet(), `DELETE FROM tickets WHERE id = 'T-1' AND a = 2 AND b = TRUE`,
		`DELETE tickets GUARDS id = 'T-1', a = 2, b = TRUE`)
}
