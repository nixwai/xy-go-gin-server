package contract

import "errors"

var (
	// ErrRevisionMismatch reports an optimistic draft revision mismatch.
	ErrRevisionMismatch = errors.New("draft revision mismatch")
	// ErrDraftConflict reports a draft uniqueness conflict.
	ErrDraftConflict = errors.New("draft already exists")
	// ErrBlankDraftConflict reports an existing blank draft conflict.
	ErrBlankDraftConflict = errors.New("blank draft already exists")
	// ErrVersionConflict reports an article version uniqueness conflict.
	ErrVersionConflict = errors.New("article version already exists")
)
