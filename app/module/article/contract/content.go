package contract

// ArticleContent 是草稿和版本共用的可编辑文章内容。
type ArticleContent struct {
	Title      string
	Summary    string
	CategoryID *uint64
	CoverURL   *string
	BodyHTML   string
}
