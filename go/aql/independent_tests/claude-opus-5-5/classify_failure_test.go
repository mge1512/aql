// generated from spec: libaql.spec.md sha256:08d49efa6399d79816fb44ac8517bc733b4eb671e2db4cdbd33de7bd3f31e000
// tests by: claude-opus-5-5

package aqltest

import (
	"testing"

	aql "github.com/mge1512/aql/go/aql"
)

type errorCase struct {
	name string
	text string
	want string
}

func runErrorCases(t *testing.T, kinds []aql.StatementKind, cases []errorCase) {
	t.Helper()
	for _, c := range cases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			expectError(t, kinds, c.text, c.want)
		})
	}
}

// The EXAMPLES of classify-failure with the read set, plus rows that have
// no EXAMPLE of their own.
func TestClassifyFailureReadTable(t *testing.T) {
	runErrorCases(t, aql.ReadSet(), []errorCase{
		// EXAMPLE: from_is_missing (R19)
		{"from_is_missing", `SELECT name WHERE status = 'open'`,
			"cannot read the statement at position 13 (WHERE status = 'open'): expected FROM and an entity." + readTail},
		// EXAMPLE: entity_is_missing (R06)
		{"entity_is_missing", `SELECT * FROM`,
			"cannot read the statement at the end of the statement: expected an entity (tickets, projects, users)." + readTail},
		// EXAMPLE: text_without_quotes (R05)
		{"text_without_quotes", `SELECT * FROM tickets WHERE status = open`,
			"text goes in single quotes: write 'open' instead of open"},
		// EXAMPLE: is_without_null (R14)
		{"is_without_null", `SELECT * FROM tickets WHERE status IS 'open'`,
			"cannot read the statement at position 39 ('open'): expected NULL after IS." + readTail},
		// EXAMPLE: left_join_is_refused (R02)
		{"left_join_is_refused", `SELECT * FROM tickets t LEFT JOIN projects p ON t.project = p.id`,
			"LEFT JOIN is not supported. JOIN returns the records that have a partner in the other entity. Form: SELECT fields FROM entity a JOIN entity b ON a.field = b.field"},
		// EXAMPLE: second_join_is_refused (R03)
		{"second_join_is_refused", `SELECT * FROM tickets t JOIN projects p ON t.project = p.id JOIN users u ON t.owner = u.id`,
			"a statement has one JOIN and reads two entities. For a third entity, send a second statement, or use: field IN (SELECT field FROM entity WHERE ...)"},
		// EXAMPLE: offset_is_refused (R01)
		{"offset_is_refused", `SELECT * FROM tickets LIMIT 10 OFFSET 20`,
			"OFFSET is not supported. Use WHERE to narrow the result and LIMIT to shorten it."},
		// EXAMPLE: limit_with_two_numbers (R01)
		{"limit_with_two_numbers", `SELECT * FROM tickets LIMIT 10, 20`,
			"OFFSET is not supported. Use WHERE to narrow the result and LIMIT to shorten it."},
		// EXAMPLE: subquery_as_a_value (R04)
		{"subquery_as_a_value", `SELECT * FROM tickets WHERE priority = (SELECT MAX(priority) FROM tickets)`,
			"a subquery stands only after IN, in the form: field IN (SELECT field FROM entity WHERE ...). Send any other subquery as its own statement first."},
		// EXAMPLE: clauses_in_another_order (R27)
		{"clauses_in_another_order", `SELECT * FROM tickets ORDER BY name WHERE status = 'open'`,
			"cannot read the statement at position 37 (WHERE status = 'open'): expected the end of the statement, or JOIN, WHERE, GROUP BY, HAVING, ORDER BY, LIMIT in this order." + readTail},
		// EXAMPLE: field_without_a_comparison (R20)
		{"field_without_a_comparison", `SELECT * FROM tickets WHERE status 'open'`,
			"cannot read the statement at position 36 ('open'): expected a comparison after the field status (=, !=, <, >, CONTAINS, LIKE, IN, IS NULL)." + readTail},
		// EXAMPLE: between_without_and (R16)
		{"between_without_and", `SELECT * FROM tickets WHERE due BETWEEN '2026-01-01' , '2026-02-01'`,
			"cannot read the statement at position 54 (, '2026-02-01'): expected AND in BETWEEN." + readTail},
		// EXAMPLE: join_without_on (R17)
		{"join_without_on", `SELECT * FROM tickets t JOIN projects p WHERE t.project = p.id`,
			"cannot read the statement at position 41 (WHERE t.project = p.id): expected ON and the join condition, in the form: ON a.field = b.field." + readTail},
		// EXAMPLE: parenthesis_that_is_not_closed (R26)
		{"parenthesis_that_is_not_closed", `SELECT * FROM tickets WHERE (status = 'open'`,
			"cannot read the statement at the end of the statement: expected ')'." + readTail},
		// EXAMPLE: count_without_an_argument (R23)
		{"count_without_an_argument", `SELECT COUNT() FROM tickets`,
			"cannot read the statement at position 14 () FROM tickets): expected a field or * inside COUNT( )." + readTail},
		// EXAMPLE: second_statement_after_the_first (R27)
		{"second_statement_after_the_first", `SELECT * FROM tickets; SELECT * FROM projects`,
			"cannot read the statement at position 24 (SELECT * FROM projects): expected the end of the statement, or JOIN, WHERE, GROUP BY, HAVING, ORDER BY, LIMIT in this order." + readTail},

		// Rows without an EXAMPLE of their own.
		{"R02_keyword_in_capitals", `SELECT * FROM tickets t right join projects p ON t.a = p.b`,
			"RIGHT JOIN is not supported. JOIN returns the records that have a partner in the other entity. Form: SELECT fields FROM entity a JOIN entity b ON a.field = b.field"},
		{"R04_select_after_lparen", `SELECT * FROM tickets WHERE (SELECT id FROM tickets)`,
			"a subquery stands only after IN, in the form: field IN (SELECT field FROM entity WHERE ...). Send any other subquery as its own statement first."},
		{"R08_nothing_after_select", `SELECT FROM tickets`,
			"cannot read the statement at position 8 (FROM tickets): expected a field, * or COUNT(*) after SELECT." + readTail},
		{"R07_nothing_after_distinct", `SELECT DISTINCT FROM tickets`,
			"cannot read the statement at position 17 (FROM tickets): expected a field after DISTINCT." + readTail},
		{"R09_nothing_after_as", `SELECT id AS FROM tickets`,
			"cannot read the statement at position 14 (FROM tickets): expected a name after AS." + readTail},
		{"R10_group_without_by", `SELECT id FROM tickets GROUP status`,
			"cannot read the statement at position 30 (status): expected BY after GROUP." + readTail},
		{"R11_order_without_by", `SELECT id FROM tickets ORDER name`,
			"cannot read the statement at position 30 (name): expected BY after ORDER." + readTail},
		{"R12_limit_with_a_text", `SELECT * FROM tickets LIMIT 'x'`,
			"cannot read the statement at position 29 ('x'): expected a whole number after LIMIT." + readTail},
		{"R13_inner_without_join", `SELECT * FROM tickets t INNER projects p`,
			"cannot read the statement at position 31 (projects p): expected JOIN after INNER." + readTail},
		{"R14_is_not_without_null", `SELECT * FROM tickets WHERE a IS NOT 1`,
			"cannot read the statement at position 38 (1): expected NULL after IS." + readTail},
		{"R15_in_without_parenthesis", `SELECT * FROM tickets WHERE a IN 'x'`,
			"cannot read the statement at position 34 ('x'): expected '(' after IN." + readTail},
		{"R18_equals_after_field_in_on", `SELECT * FROM tickets t JOIN projects p ON t.a p.b`,
			"cannot read the statement at position 48 (p.b): expected = after the field t.a." + readTail},
		{"R21_comparison_after_a_call", `SELECT * FROM tickets HAVING COUNT(*) 5`,
			"cannot read the statement at position 39 (5): expected a comparison (=, !=, <, >, CONTAINS, LIKE, IN, IS NULL)." + readTail},
		{"R22_value_after_operator", `SELECT * FROM tickets WHERE a = )`,
			"cannot read the statement at position 33 ()): expected a value in single quotes." + readTail},
		{"R24_nothing_inside_sum", `SELECT sum() FROM tickets`,
			"cannot read the statement at position 12 () FROM tickets): expected a field inside SUM( )." + readTail},
		{"R25_star_can_come_next", `SELECT a, FROM tickets`,
			"cannot read the statement at position 11 (FROM tickets): expected a field, * or COUNT(*)." + readTail},
		{"R28_word_can_come_next", `SELECT * FROM tickets GROUP BY 'x'`,
			"cannot read the statement at position 32 ('x'): expected a field name." + readTail},
		{"R28_after_the_equals_of_on", `SELECT * FROM tickets t JOIN projects p ON t.a = 'x'`,
			"cannot read the statement at position 50 ('x'): expected a field name." + readTail},
		{"excerpt_is_cut", `SELECT * FROM tickets ORDER BY name WHERE status = 'open' AND priority = 1`,
			"cannot read the statement at position 37 (WHERE status = 'open' AN): expected the end of the statement, or JOIN, WHERE, GROUP BY, HAVING, ORDER BY, LIMIT in this order." + readTail},
	})
}

// The describe table.
func TestClassifyFailureDescribeTable(t *testing.T) {
	runErrorCases(t, aql.ReadSet(), []errorCase{
		// EXAMPLE: describe_with_more_text (D01)
		{"describe_with_more_text", `DESCRIBE tickets WHERE status = 'open'`,
			"DESCRIBE tickets lists the fields of tickets and takes nothing else. To read records: SELECT id, name, status FROM tickets WHERE project = 'P-1'"},
		// EXAMPLE: describe_with_a_text (D02)
		{"describe_with_a_text", `DESCRIBE 'tickets'`,
			"DESCRIBE takes the name of one entity: tickets, projects, users. DESCRIBE alone lists the entities."},
		{"D01_two_words", `DESCRIBE tickets projects`,
			"DESCRIBE tickets lists the fields of tickets and takes nothing else. To read records: SELECT id, name, status FROM tickets WHERE project = 'P-1'"},
		{"D02_star", `DESCRIBE *`,
			"DESCRIBE takes the name of one entity: tickets, projects, users. DESCRIBE alone lists the entities."},
	})
}

// The write table.
func TestClassifyFailureWriteTable(t *testing.T) {
	runErrorCases(t, aql.WriteSet(), []errorCase{
		// EXAMPLE: insert_without_into (X06)
		{"insert_without_into", `INSERT tickets (name) VALUES ('x')`,
			"expected INTO after INSERT." + writeTail},
		// EXAMPLE: insert_without_field_names (X11)
		{"insert_without_field_names", `INSERT INTO tickets VALUES ('x')`,
			"expected ( and the field names after the entity." + writeTail},
		// EXAMPLE: insert_with_two_rows (X05)
		{"insert_with_two_rows", `INSERT INTO tickets (name) VALUES ('x'), ('y')`,
			"one INSERT creates one record. Send one statement per record."},
		// EXAMPLE: update_without_where (X02)
		{"update_without_where", `UPDATE tickets SET status = 'closed'`,
			"UPDATE needs WHERE id = '...' with the id of the one record to change." + writeTail},
		// EXAMPLE: update_with_an_expression (X03)
		{"update_with_an_expression", `UPDATE tickets SET priority = 2 * 3 WHERE id = 'T-17'`,
			"a field can only be set to a value, not to an expression"},
		// EXAMPLE: delete_with_an_alias (X04)
		{"delete_with_an_alias", `DELETE FROM tickets t WHERE id = 'T-17'`,
			"expected WHERE after the entity." + writeTail},
		// EXAMPLE: text_after_a_write_statement (X18)
		{"text_after_a_write_statement", `DELETE FROM tickets WHERE id = 'T-17' LIMIT 1`,
			"unexpected text at position 39 (LIMIT 1). One statement, one record." + writeTail},
		// EXAMPLE: value_without_quotes_in_insert (X01)
		{"value_without_quotes_in_insert", `INSERT INTO tickets (name) VALUES (open)`,
			"text goes in single quotes: write 'open' instead of open"},

		// Rows without an EXAMPLE of their own.
		{"X02_delete_with_semicolon", `DELETE FROM tickets;`,
			"DELETE needs WHERE id = '...' with the id of the one record to change." + writeTail},
		{"X07_delete_without_from", `DELETE tickets WHERE id = 'x'`,
			"expected FROM after DELETE." + writeTail},
		{"X08_insert_without_entity", `INSERT INTO (name) VALUES ('x')`,
			"expected an entity at position 13 ((name) VALUES ('x'))." + writeTail},
		{"X08_update_without_entity", `UPDATE SET a = 'x' WHERE id = 'y'`,
			"expected an entity at position 8 (SET a = 'x' WHERE id = ')." + writeTail},
		{"X08_delete_from_without_entity", `DELETE FROM WHERE id = 'x'`,
			"expected an entity at position 13 (WHERE id = 'x')." + writeTail},
		{"X09_update_without_set", `UPDATE tickets status = 'x' WHERE id = 'T-1'`,
			"expected SET after the entity." + writeTail},
		{"X10_values_without_parenthesis", `INSERT INTO tickets (name) VALUES 'x'`,
			"expected ( after VALUES." + writeTail},
		{"X12_values_missing", `INSERT INTO tickets (name) ('x')`,
			"expected VALUES at position 28 (('x'))." + writeTail},
		{"X13_assignment_without_equals", `UPDATE tickets SET status 'x' WHERE id = 'T-1'`,
			"expected = after the field status." + writeTail},
		{"X14_value_missing", `UPDATE tickets SET status = WHERE id = 'T-1'`,
			"expected a value in single quotes at position 29 (WHERE id = 'T-1')." + writeTail},
		{"X15_values_not_closed", `INSERT INTO tickets (name) VALUES ('x'`,
			"expected ) after the values at the end of the statement." + writeTail},
		{"X16_field_names_not_closed", `INSERT INTO tickets (name VALUES ('x')`,
			"expected ) after the field names at position 27 (VALUES ('x'))." + writeTail},
		{"X17_field_name_missing", `UPDATE tickets SET 'a' = 'x' WHERE id = 'T-1'`,
			"expected a field name at position 20 ('a' = 'x' WHERE id = 'T-)." + writeTail},
		{"X17_no_field_names", `INSERT INTO tickets () VALUES ('x')`,
			"expected a field name at position 22 () VALUES ('x'))." + writeTail},
		{"X19_every_other_case", `DELETE FROM tickets WHERE id IS 'x'`,
			"cannot read the statement at position 33 ('x')." + writeTail},
	})
}
