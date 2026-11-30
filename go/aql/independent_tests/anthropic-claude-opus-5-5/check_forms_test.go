// generated from spec: libaql.spec.md sha256:5b571ff4c9f706301edc911e62c936badb3abde9c910bb1babf4abb79a93d638
// tests by: anthropic-claude-opus-5-5

package aqltest

import (
	"strings"
	"testing"
)

func TestCheckForms(t *testing.T) {
	runErrorCases(t, []errorCase{
		// EXAMPLE: like_pattern_above_the_limit
		{"like_pattern_above_the_limit", false, "SELECT id FROM tickets WHERE name LIKE '" + strings.Repeat("x", 201) + "'",
			"the pattern of LIKE has 201 characters, and a pattern has at most 200. Use a shorter pattern, or CONTAINS with a part of the text."},
		// EXAMPLE: aggregate_in_where
		{"aggregate_in_where", false, `SELECT status FROM tickets WHERE COUNT(*) > 5 GROUP BY status`,
			"COUNT( ) cannot stand in WHERE. Use it after GROUP BY, in the form: SELECT field, COUNT(*) FROM entity GROUP BY field HAVING COUNT(*) > 1"},
		// C04 in the WHERE of a subquery, with the function in capital letters
		{"aggregate_in_where_of_a_subquery", false, `SELECT id FROM tickets WHERE project IN (SELECT id FROM projects WHERE max(size) > 5)`,
			"MAX( ) cannot stand in WHERE. Use it after GROUP BY, in the form: SELECT field, COUNT(*) FROM entity GROUP BY field HAVING COUNT(*) > 1"},
		// EXAMPLE: subquery_inside_a_subquery
		{"subquery_inside_a_subquery", false, `SELECT id FROM tickets WHERE project IN (SELECT id FROM projects WHERE owner IN (SELECT id FROM users WHERE team = 'x'))`,
			"a subquery cannot contain another subquery. Send the inner one as its own statement first."},
		// EXAMPLE: subquery_with_two_items
		{"subquery_with_two_items", false, `SELECT id FROM tickets WHERE project IN (SELECT id, name FROM projects)`,
			"a subquery selects one field, in the form: field IN (SELECT field FROM entity WHERE ...)"},
		// C06 with the item *
		{"subquery_with_star", false, `SELECT id FROM tickets WHERE project IN (SELECT * FROM projects)`,
			"a subquery selects one field, in the form: field IN (SELECT field FROM entity WHERE ...)"},
		// EXAMPLE: star_inside_sum
		{"star_inside_sum", false, `SELECT SUM(*) FROM tickets`,
			"cannot read the statement at position 12 (*) FROM tickets): expected a field inside SUM( )." + readTail},
		// C03: SUM with a NUMBER
		{"number_inside_avg", false, `SELECT avg(3) FROM tickets`,
			"cannot read the statement at position 12 (3) FROM tickets): expected a field inside AVG( )." + readTail},
		// EXAMPLE: limit_that_is_not_whole
		{"limit_that_is_not_whole", false, `SELECT * FROM tickets LIMIT 2.5`,
			"cannot read the statement at position 29 (2.5): expected a whole number after LIMIT." + readTail},
		// EXAMPLE: number_is_read_as_written
		{"number_is_read_as_written", false, `SELECT * FROM tickets LIMIT 10.0`,
			"cannot read the statement at position 29 (10.0): expected a whole number after LIMIT." + readTail},
		// C07: a run with more than 9 digits, and a run that starts with -
		{"limit_with_ten_digits", false, `SELECT * FROM tickets LIMIT 0000000001`,
			"cannot read the statement at position 29 (0000000001): expected a whole number after LIMIT." + readTail},
		{"limit_minus_zero", false, `SELECT * FROM tickets LIMIT -0`,
			"cannot read the statement at position 29 (-0): expected a whole number after LIMIT." + readTail},
		// EXAMPLE: count_of_a_number_is_read_as_written
		{"count_of_a_number_is_read_as_written", false, `SELECT COUNT(01) FROM tickets`,
			"cannot read the statement at position 14 (01) FROM tickets): expected a field or * inside COUNT( )." + readTail},
		// EXAMPLE: null_after_an_ordering_operator
		{"null_after_an_ordering_operator", false, `SELECT * FROM tickets WHERE priority > NULL`,
			"cannot read the statement at position 40 (NULL): expected a value in single quotes." + readTail},
		// C08 as a value of BETWEEN
		{"null_in_between", false, `SELECT * FROM tickets WHERE priority BETWEEN 1 AND NULL`,
			"cannot read the statement at position 52 (NULL): expected a value in single quotes." + readTail},
		// EXAMPLE: null_as_a_written_value
		{"null_as_a_written_value", true, `UPDATE tickets SET owner = NULL WHERE id = 'T-17'`,
			"NULL cannot be written. Leave the field out."},
		// C10 in VALUES
		{"null_in_values", true, `INSERT INTO tickets (owner) VALUES (NULL)`,
			"NULL cannot be written. Leave the field out."},
		// EXAMPLE: columns_and_values_differ
		{"columns_and_values_differ", true, `INSERT INTO tickets (name, priority) VALUES ('x')`,
			"2 fields but 1 values. Write one value for each field: INSERT INTO entity (field, ...) VALUES ('value', ...)"},
		// EXAMPLE: or_in_the_where_of_a_write_statement
		{"or_in_the_where_of_a_write_statement", true, `UPDATE tickets SET status = 'closed' WHERE id = 'T-17' OR id = 'T-18'`,
			"one statement changes one record: the WHERE must start with id = '...'. Further conditions are joined with AND and have the form field = 'value'. To change several records, find their ids with the query tool and send one statement per record."},
		// C12: an LPAREN in the WHERE of a DELETE
		{"parenthesis_in_the_where_of_a_delete", true, `DELETE FROM tickets WHERE (id = 'T-17')`,
			"one statement changes one record: the WHERE must start with id = '...'. Further conditions are joined with AND and have the form field = 'value'. To change several records, find their ids with the query tool and send one statement per record."},
		// EXAMPLE: other_comparison_in_a_guard
		{"other_comparison_in_a_guard", true, `UPDATE tickets SET status = 'closed' WHERE id = 'T-17' AND priority > 2`,
			"after WHERE id = '...', further conditions must have the form AND field = 'value'. For a field without a value write: AND field = ''"},
		// C13: NULL as a value in a guard
		{"null_in_a_guard", true, `DELETE FROM tickets WHERE id = NULL`,
			"after WHERE id = '...', further conditions must have the form AND field = 'value'. For a field without a value write: AND field = ''"},
		// C13 comes first when its token comes first: IN before the LPAREN of C12
		{"in_before_parenthesis_in_a_guard", true, `DELETE FROM tickets WHERE id IN ('a', 'b')`,
			"after WHERE id = '...', further conditions must have the form AND field = 'value'. For a field without a value write: AND field = ''"},
	})
}

// Boundary of MaxPatternLength: a pattern of 200 characters is read.
func TestLikePatternAtTheLimit(t *testing.T) {
	mustParse(t, false, "SELECT id FROM tickets WHERE name LIKE '"+strings.Repeat("ä", 200)+"'")
}

// C02: COUNT(1) is the one NUMBER that COUNT takes; LIMIT with 9 digits is read.
func TestFormsThatAreAccepted(t *testing.T) {
	mustParse(t, false, `SELECT COUNT(1) FROM tickets LIMIT 999999999`)
	mustParse(t, false, `SELECT status FROM tickets GROUP BY status HAVING COUNT(*) > 1`)
	mustParse(t, true, `UPDATE tickets SET status = 'x' WHERE id = 'T-1' AND owner = ''`)
}
