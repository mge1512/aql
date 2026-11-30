// generated from spec: libaql.spec.md sha256:5b571ff4c9f706301edc911e62c936badb3abde9c910bb1babf4abb79a93d638

package aql

// RefuseWithoutID builds the error for an UPDATE or a DELETE that
// ParseStatement has read and whose WHERE does not start with the id of
// the record (BEHAVIOR refuse-without-id). Only the server knows which
// field of an entity is the id. The message is the one of row C12 of
// check-forms. The result is never nil.
func RefuseWithoutID() *AqlError {
	// Step 1.
	return errW05()
}
