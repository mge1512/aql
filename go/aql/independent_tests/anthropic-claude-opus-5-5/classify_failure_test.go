// generated from spec: libaql.spec.md sha256:5b571ff4c9f706301edc911e62c936badb3abde9c910bb1babf4abb79a93d638
// tests by: anthropic-claude-opus-5-5

package aqltest

import "testing"

func TestClassifyFailureReadTable(t *testing.T) {
	runErrorCases(t, []errorCase{
		// EXAMPLE: from_is_missing
		{"from_is_missing", false, `SELECT name WHERE status = 'open'`,
			"cannot read the statement at position 13 (WHERE status = 'open'): expected FROM and an entity." + readTail},
		// EXAMPLE: entity_is_missing
		{"entity_is_missing", false, `SELECT * FROM`,
			"cannot read the statement at the end of the statement: expected an entity (tickets, projects, users)." + readTail},
		// EXAMPLE: text_without_quotes
		{"text_without_quotes", false, `SELECT * FROM tickets WHERE status = open`,
			"text goes in single quotes: write 'open' instead of open"},
		// EXAMPLE: is_without_null
		{"is_without_null", false, `SELECT * FROM tickets WHERE status IS 'open'`,
			"cannot read the statement at position 39 ('open'): expected NULL after IS." + readTail},
		// EXAMPLE: left_join_is_refused
		{"left_join_is_refused", false, `SELECT * FROM tickets t LEFT JOIN projects p ON t.project = p.id`,
			"LEFT JOIN is not supported. JOIN returns the records that have a partner in the other entity. Form: SELECT fields FROM entity a JOIN entity b ON a.field = b.field"},
		// R02 with the keyword in small letters: <KEYWORD> is in capital letters
		{"full_join_in_small_letters", false, `SELECT * FROM tickets t full JOIN projects p ON t.project = p.id`,
			"FULL JOIN is not supported. JOIN returns the records that have a partner in the other entity. Form: SELECT fields FROM entity a JOIN entity b ON a.field = b.field"},
		// EXAMPLE: second_join_is_refused
		{"second_join_is_refused", false, `SELECT * FROM tickets t JOIN projects p ON t.project = p.id JOIN users u ON t.owner = u.id`,
			"a statement has one JOIN and reads two entities. For a third entity, send a second statement, or use: field IN (SELECT field FROM entity WHERE ...)"},
		// EXAMPLE: offset_is_refused
		{"offset_is_refused", false, `SELECT * FROM tickets LIMIT 10 OFFSET 20`,
			"OFFSET is not supported. Use WHERE to narrow the result and LIMIT to shorten it."},
		// EXAMPLE: limit_with_two_numbers
		{"limit_with_two_numbers", false, `SELECT * FROM tickets LIMIT 10, 20`,
			"OFFSET is not supported. Use WHERE to narrow the result and LIMIT to shorten it."},
		// EXAMPLE: subquery_as_a_value
		{"subquery_as_a_value", false, `SELECT * FROM tickets WHERE priority = (SELECT MAX(priority) FROM tickets)`,
			"a subquery stands only after IN, in the form: field IN (SELECT field FROM entity WHERE ...). Send any other subquery as its own statement first."},
		// EXAMPLE: clauses_in_another_order
		{"clauses_in_another_order", false, `SELECT * FROM tickets ORDER BY name WHERE status = 'open'`,
			"cannot read the statement at position 37 (WHERE status = 'open'): expected the end of the statement, or JOIN, WHERE, GROUP BY, HAVING, ORDER BY, LIMIT in this order." + readTail},
		// EXAMPLE: field_without_a_comparison
		{"field_without_a_comparison", false, `SELECT * FROM tickets WHERE status 'open'`,
			"cannot read the statement at position 36 ('open'): expected a comparison after the field status (=, !=, <, >, CONTAINS, LIKE, IN, IS NULL)." + readTail},
		// EXAMPLE: between_without_and
		{"between_without_and", false, `SELECT * FROM tickets WHERE due BETWEEN '2026-01-01' , '2026-02-01'`,
			"cannot read the statement at position 54 (, '2026-02-01'): expected AND in BETWEEN." + readTail},
		// EXAMPLE: join_without_on
		{"join_without_on", false, `SELECT * FROM tickets t JOIN projects p WHERE t.project = p.id`,
			"cannot read the statement at position 41 (WHERE t.project = p.id): expected ON and the join condition, in the form: ON a.field = b.field." + readTail},
		// EXAMPLE: parenthesis_that_is_not_closed
		{"parenthesis_that_is_not_closed", false, `SELECT * FROM tickets WHERE (status = 'open'`,
			"cannot read the statement at the end of the statement: expected ')'." + readTail},
		// EXAMPLE: count_without_an_argument
		{"count_without_an_argument", false, `SELECT COUNT() FROM tickets`,
			"cannot read the statement at position 14 () FROM tickets): expected a field or * inside COUNT( )." + readTail},
		// R24: <FUNCTION> is the text of P2 in capital letters
		{"sum_without_an_argument", false, `SELECT sum() FROM tickets`,
			"cannot read the statement at position 12 () FROM tickets): expected a field inside SUM( )." + readTail},
		// EXAMPLE: second_statement_after_the_first
		{"second_statement_after_the_first", false, `SELECT * FROM tickets; SELECT * FROM projects`,
			"cannot read the statement at position 24 (SELECT * FROM projects): expected the end of the statement, or JOIN, WHERE, GROUP BY, HAVING, ORDER BY, LIMIT in this order." + readTail},
		// R08: P is SELECT; <where> has at most ExcerptLength characters
		{"nothing_after_select", false, `SELECT FROM tickets WHERE status = 'open'`,
			"cannot read the statement at position 8 (FROM tickets WHERE statu): expected a field, * or COUNT(*) after SELECT." + readTail},
		// R12: P is LIMIT
		{"limit_without_a_number", false, `SELECT * FROM tickets LIMIT 'x'`,
			"cannot read the statement at position 29 ('x'): expected a whole number after LIMIT." + readTail},
		// R15: P is IN
		{"in_without_parenthesis", false, `SELECT * FROM tickets WHERE status IN 'x'`,
			"cannot read the statement at position 39 ('x'): expected '(' after IN." + readTail},
	})
}

func TestClassifyFailureDescribeTable(t *testing.T) {
	runErrorCases(t, []errorCase{
		// EXAMPLE: describe_with_more_text
		{"describe_with_more_text", false, `DESCRIBE tickets WHERE status = 'open'`,
			"DESCRIBE tickets lists the fields of tickets and takes nothing else. To read records: SELECT id, name, status FROM tickets WHERE project = 'P-1'"},
		// EXAMPLE: describe_with_a_text
		{"describe_with_a_text", false, `DESCRIBE 'tickets'`,
			"DESCRIBE takes the name of one entity: tickets, projects, users. DESCRIBE alone lists the entities."},
	})
}

func TestClassifyFailureWriteTable(t *testing.T) {
	runErrorCases(t, []errorCase{
		// EXAMPLE: insert_without_into
		{"insert_without_into", true, `INSERT tickets (name) VALUES ('x')`,
			"expected INTO after INSERT." + writeTail},
		// EXAMPLE: insert_without_field_names
		{"insert_without_field_names", true, `INSERT INTO tickets VALUES ('x')`,
			"expected ( and the field names after the entity." + writeTail},
		// EXAMPLE: insert_with_two_rows
		{"insert_with_two_rows", true, `INSERT INTO tickets (name) VALUES ('x'), ('y')`,
			"one INSERT creates one record. Send one statement per record."},
		// EXAMPLE: update_without_where
		{"update_without_where", true, `UPDATE tickets SET status = 'closed'`,
			"UPDATE needs WHERE id = '...' with the id of the one record to change." + writeTail},
		// X02 for DELETE
		{"delete_without_where", true, `DELETE FROM tickets;`,
			"DELETE needs WHERE id = '...' with the id of the one record to change." + writeTail},
		// EXAMPLE: update_with_an_expression
		{"update_with_an_expression", true, `UPDATE tickets SET priority = 2 * 3 WHERE id = 'T-17'`,
			"a field can only be set to a value, not to an expression"},
		// EXAMPLE: delete_with_an_alias
		{"delete_with_an_alias", true, `DELETE FROM tickets t WHERE id = 'T-17'`,
			"expected WHERE after the entity." + writeTail},
		// EXAMPLE: text_after_a_write_statement
		{"text_after_a_write_statement", true, `DELETE FROM tickets WHERE id = 'T-17' LIMIT 1`,
			"unexpected text at position 39 (LIMIT 1). One statement, one record." + writeTail},
		// EXAMPLE: value_without_quotes_in_insert
		{"value_without_quotes_in_insert", true, `INSERT INTO tickets (name) VALUES (open)`,
			"text goes in single quotes: write 'open' instead of open"},
		// X07: P is DELETE
		{"delete_without_from", true, `DELETE tickets WHERE id = 'T-17'`,
			"expected FROM after DELETE." + writeTail},
		// X08: P is UPDATE
		{"update_without_entity", true, `UPDATE SET status = 'x' WHERE id = 'T-17'`,
			"expected an entity at position 8 (SET status = 'x' WHERE i)." + writeTail},
		// X09: SET can come next
		{"update_without_set", true, `UPDATE tickets status = 'x' WHERE id = 'T-17'`,
			"expected SET after the entity." + writeTail},
	})
}
