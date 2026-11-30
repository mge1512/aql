// generated from spec: libaql.spec.md sha256:5b571ff4c9f706301edc911e62c936badb3abde9c910bb1babf4abb79a93d638

package aql

import "unicode/utf8"

// RefuseAt builds the error for a statement that the server refuses at one
// place (BEHAVIOR refuse-at). text is the statement as ParseStatement got
// it, kind its kind, and position the place in characters from 1; the
// position 0 stands for none, the end of the statement. what is what the
// server expects at that place; it is in the message as the server wrote
// it. A kind that is none of the five constants is taken as KindSelect.
// The result is never nil.
func RefuseAt(text string, kind StatementKind, position uint32, what string, guide Guide) *AqlError {
	// Step 1: the text as a whole.
	if err := checkText(text); err != nil {
		return err
	}
	mc := &msgContext{text: text, guide: guide}
	// Step 2: the place.
	p := refusePlace(text, position)
	switch kind {
	case KindInsert, KindUpdate, KindDelete:
		// Step 4.
		if what == "" {
			return mc.errW03(lit("cannot read the statement at " + mc.where(p) + "."))
		}
		return mc.errW03(lit("expected " + what + " at " + mc.where(p) + "."))
	default:
		// Step 3.
		if what == "" {
			return mc.errS03(p)
		}
		return mc.errS03(p, lit(what))
	}
}

// refusePlace is step 2 of refuse-at.
func refusePlace(text string, position uint32) place {
	// 2a and 2b: none, 0, or above the number of characters.
	if position == 0 || int64(position) > int64(utf8.RuneCountInString(text)) {
		return endPlace
	}
	off := 0
	for k := uint32(1); k < position; k++ {
		_, w := utf8.DecodeRuneInString(text[off:])
		off += w
	}
	// 2c: only white space follows.
	if trimSpace(text[off:]) == "" {
		return endPlace
	}
	// 2d.
	return place{pos: position, off: off}
}
