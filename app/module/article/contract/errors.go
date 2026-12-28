package contract

import "errors"

var (
	// ErrRevisionMismatch 表示草稿乐观锁修订号不匹配。
	ErrRevisionMismatch = errors.New("draft revision mismatch")
	// ErrDraftConflict 表示草稿唯一性冲突。
	ErrDraftConflict = errors.New("draft already exists")
	// ErrBlankDraftConflict 表示已存在空白草稿。
	ErrBlankDraftConflict = errors.New("blank draft already exists")
	// ErrVersionConflict 表示文章版本唯一性冲突。
	ErrVersionConflict = errors.New("article version already exists")
)
