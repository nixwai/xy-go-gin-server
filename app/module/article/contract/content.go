package contract

// ArticleContent is the editable content shared by drafts and versions.
type ArticleContent struct {
	Title      string
	Summary    string
	CategoryID *uint64
	CoverURL   *string
	BodyHTML   string
}
