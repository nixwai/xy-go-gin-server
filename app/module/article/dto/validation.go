package dto

import (
	"regexp"
	"strconv"

	"github.com/nixwai/xy-go-gin-server/app/ginext"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

var idPattern = regexp.MustCompile(`^[1-9][0-9]{0,19}$`)

const (
	articleTitleLimit   = 40
	articleSummaryLimit = 100
	articleBodyLimit    = 1024 * 1024
	rejectReasonLimit   = 500
	ArticleTitleLimit   = articleTitleLimit
	ArticleSummaryLimit = articleSummaryLimit
	ArticleBodyLimit    = articleBodyLimit
	RejectReasonLimit   = rejectReasonLimit
)

// ValidID reports whether value matches the public positive integer ID format.
func ValidID(value string) bool { return idPattern.MatchString(value) }

func parseID(value string) (uint64, error) {
	if !ValidID(value) {
		return 0, badRequest("记录 ID 必须为正整数字符串")
	}
	id, err := strconv.ParseUint(value, 10, 64)
	if err != nil || id == 0 {
		return 0, badRequest("记录 ID 必须为正整数字符串")
	}
	return id, nil
}

func badRequest(message string) error { return response.New(response.CodeBadRequest, message) }

func articleIDField(name, message string) ginext.Field {
	return ginext.RequiredField(name, ginext.MatchesRule(idPattern, message), ginext.IsStringRule("记录 ID 必须为字符串"))
}

func articleRevisionField() ginext.Field {
	return ginext.RequiredField("revision",
		ginext.MaxRule(2147483647, "草稿修订号超出允许范围"),
		ginext.MinRule(0, "草稿修订号不能小于0"),
		ginext.IsIntRule("草稿修订号必须为整数"),
	)
}

func articleDraftFilterFields() []ginext.Field {
	return []ginext.Field{
		ginext.OptionalField("title", ginext.MaxLengthRule(40, "标题不能超过40个字符"), ginext.IsStringRule("标题必须为字符串")),
		ginext.OptionalField("categoryId", ginext.MatchesRule(idPattern, "分类 ID 必须为正整数字符串"), ginext.IsStringRule("分类 ID 必须为字符串")),
	}
}

// ValidationSchema mirrors PageQueryDto.
func (PageQuery) ValidationSchema() ginext.Schema {
	return ginext.Schema{Fields: ginext.PageFields()}
}

// ValidationSchema mirrors ArticleCategoryQueryDto used by category-options.
func (CategoryOptionsQuery) ValidationSchema() ginext.Schema {
	fields := []ginext.Field{
		ginext.OptionalField("name", ginext.MaxLengthRule(128, "名称过长"), ginext.IsStringRule("名称必须为字符串")),
		ginext.OptionalField("createdByName", ginext.MaxLengthRule(128, "创建人过长"), ginext.IsStringRule("创建人必须为字符串")),
		ginext.OptionalField("createdFrom", ginext.IsISO8601Rule(true, "创建开始时间格式无效")),
		ginext.OptionalField("createdTo", ginext.IsISO8601Rule(true, "创建结束时间格式无效")),
	}
	fields = append(fields, ginext.PageFields()...)
	return ginext.Schema{Fields: fields}
}

// ValidationSchema mirrors ArticleQueryDto.
func (ArticleQuery) ValidationSchema() ginext.Schema {
	fields := []ginext.Field{
		ginext.OptionalField("createdByName", ginext.MaxLengthRule(128, "首次发布人过长"), ginext.IsStringRule("首次发布人必须为字符串")),
		ginext.OptionalField("publishedByName", ginext.MaxLengthRule(128, "发布人过长"), ginext.IsStringRule("发布人必须为字符串")),
		ginext.OptionalField("publishedFrom", ginext.IsISO8601Rule(true, "发布开始时间格式无效")),
		ginext.OptionalField("publishedTo", ginext.IsISO8601Rule(true, "发布结束时间格式无效")),
		ginext.OptionalField("isOnline", ginext.IsBooleanRule("上下架状态必须为布尔值")).AsBooleanString(),
	}
	fields = append(fields, ginext.PageFields()...)
	fields = append(fields, articleDraftFilterFields()...)
	return ginext.Schema{Fields: fields}
}

// ValidationSchema mirrors ArticleDraftQueryDto.
func (DraftQuery) ValidationSchema() ginext.Schema {
	fields := articleDraftFilterFields()
	fields = append(fields, ginext.PageFields()...)
	return ginext.Schema{Fields: fields}
}

// ValidationSchema mirrors ArticleReviewQueryDto.
func (ReviewQuery) ValidationSchema() ginext.Schema {
	fields := []ginext.Field{
		ginext.OptionalField("submittedByName", ginext.MaxLengthRule(128, "提交人过长"), ginext.IsStringRule("提交人必须为字符串")),
		ginext.OptionalField("submittedFrom", ginext.IsISO8601Rule(true, "提交开始时间格式无效")),
		ginext.OptionalField("submittedTo", ginext.IsISO8601Rule(true, "提交结束时间格式无效")),
	}
	fields = append(fields, ginext.PageFields()...)
	fields = append(fields, articleDraftFilterFields()...)
	return ginext.Schema{Fields: fields}
}

// ValidationSchema mirrors ArticleIdDto.
func (ArticleIDQuery) ValidationSchema() ginext.Schema {
	return ginext.Schema{Fields: []ginext.Field{articleIDField("id", "记录 ID 必须为正整数字符串")}}
}

// ValidationSchema mirrors ArticleContentQueryDto.
func (ContentQuery) ValidationSchema() ginext.Schema {
	return ginext.Schema{Fields: []ginext.Field{
		ginext.IfPresentField("versionId", ginext.MatchesRule(idPattern, "版本 ID 必须为正整数字符串"), ginext.IsStringRule("版本 ID 必须为字符串")),
		articleIDField("id", "记录 ID 必须为正整数字符串"),
	}}
}

// ValidationSchema mirrors ArticleVersionQueryDto.
func (VersionQuery) ValidationSchema() ginext.Schema {
	fields := []ginext.Field{
		ginext.RequiredField("articleId", ginext.MatchesRule(idPattern, "文章 ID 必须为正整数字符串"), ginext.IsStringRule("文章 ID 必须为字符串")),
	}
	fields = append(fields, ginext.PageFields()...)
	return ginext.Schema{Fields: fields}
}

// ValidationSchema mirrors ArticleReviewDetailQueryDto.
func (ReviewDetailQuery) ValidationSchema() ginext.Schema {
	return ginext.Schema{Fields: []ginext.Field{
		ginext.RequiredField("versionId", ginext.MatchesRule(idPattern, "版本 ID 必须为正整数字符串"), ginext.IsStringRule("版本 ID 必须为字符串")),
	}}
}

// ValidationSchema mirrors ArticleDraftOpenDto.
func (DraftOpenRequest) ValidationSchema() ginext.Schema {
	return ginext.Schema{Fields: []ginext.Field{
		ginext.RequiredField("articleId", ginext.MatchesRule(idPattern, "文章 ID 必须为正整数字符串"), ginext.IsStringRule("文章 ID 必须为字符串")),
		ginext.OptionalField("sourceVersionId", ginext.MatchesRule(idPattern, "版本 ID 必须为正整数字符串"), ginext.IsStringRule("版本 ID 必须为字符串")),
	}}
}

// ValidationSchema mirrors ArticleDraftRevisionDto.
func (DraftRevisionRequest) ValidationSchema() ginext.Schema {
	return ginext.Schema{Fields: []ginext.Field{
		articleRevisionField(),
		articleIDField("id", "记录 ID 必须为正整数字符串"),
	}}
}

// ValidationSchema mirrors ArticleDraftResetDto.
func (DraftResetRequest) ValidationSchema() ginext.Schema {
	return ginext.Schema{Fields: []ginext.Field{
		ginext.RequiredField("sourceVersionId", ginext.MatchesRule(idPattern, "版本 ID 必须为正整数字符串"), ginext.IsStringRule("版本 ID 必须为字符串")),
		articleIDField("id", "记录 ID 必须为正整数字符串"),
		articleRevisionField(),
	}}
}

// ValidationSchema mirrors ArticleDraftSaveDto.
func (DraftSaveRequest) ValidationSchema() ginext.Schema {
	return ginext.Schema{Fields: []ginext.Field{
		ginext.RequiredField("title", ginext.MaxLengthRule(articleTitleLimit, "标题不能超过40个字符"), ginext.IsStringRule("标题必须为字符串")),
		ginext.RequiredField("summary", ginext.MaxLengthRule(articleSummaryLimit, "摘要不能超过100个字符"), ginext.IsStringRule("摘要必须为字符串")),
		ginext.IfNotNullField("categoryId", ginext.MatchesRule(idPattern, "分类 ID 必须为正整数字符串"), ginext.IsStringRule("分类 ID 必须为字符串或null")),
		ginext.IfNotNullField("coverUrl", ginext.MaxLengthRule(2048, "封面地址过长"), ginext.IsStringRule("封面地址必须为字符串或null")),
		ginext.RequiredField("bodyHtml", ginext.MaxLengthRule(articleBodyLimit, "正文 HTML 不能超过1 MiB"), ginext.IsStringRule("正文必须为字符串")),
		articleIDField("id", "记录 ID 必须为正整数字符串"),
		articleRevisionField(),
	}}
}

// ValidationSchema mirrors ArticleReviewSubmitDto.
func (ReviewSubmitRequest) ValidationSchema() ginext.Schema {
	return ginext.Schema{Fields: []ginext.Field{
		ginext.IfNotNullField("expectedCurrentVersionId", ginext.MatchesRule(idPattern, "当前版本 ID 必须为正整数字符串"), ginext.IsStringRule("当前版本 ID 必须为字符串或null")),
		articleIDField("id", "记录 ID 必须为正整数字符串"),
		articleRevisionField(),
	}}
}

// ValidationSchema mirrors ArticleReviewActionDto.
func (ReviewActionRequest) ValidationSchema() ginext.Schema {
	return ginext.Schema{Fields: []ginext.Field{
		ginext.RequiredField("versionId", ginext.MatchesRule(idPattern, "版本 ID 必须为正整数字符串"), ginext.IsStringRule("版本 ID 必须为字符串")),
		ginext.IfNotNullField("expectedCurrentVersionId", ginext.MatchesRule(idPattern, "文章版本 ID 必须为正整数字符串"), ginext.IsStringRule("文章版本 ID 必须为字符串或null")),
	}}
}

// ValidationSchema mirrors ArticleReviewRejectDto.
func (ReviewRejectRequest) ValidationSchema() ginext.Schema {
	return ginext.Schema{Fields: []ginext.Field{
		ginext.OptionalField("reason", ginext.MaxLengthRule(rejectReasonLimit, "驳回原因不能超过500个字符"), ginext.IsStringRule("驳回原因必须为字符串")).Trim(),
		ginext.RequiredField("versionId", ginext.MatchesRule(idPattern, "版本 ID 必须为正整数字符串"), ginext.IsStringRule("版本 ID 必须为字符串")),
		ginext.IfNotNullField("expectedCurrentVersionId", ginext.MatchesRule(idPattern, "文章版本 ID 必须为正整数字符串"), ginext.IsStringRule("文章版本 ID 必须为字符串或null")),
	}}
}

// ValidationSchema mirrors ArticleStatusDto.
func (StatusRequest) ValidationSchema() ginext.Schema {
	return ginext.Schema{Fields: []ginext.Field{
		ginext.RequiredField("isOnline", ginext.IsBooleanRule("上下架状态必须为布尔值")),
		articleIDField("id", "记录 ID 必须为正整数字符串"),
	}}
}
