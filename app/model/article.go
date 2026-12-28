package model

import "time"

const (
	// ArticleVersionPending 表示文章版本正在等待审核。
	ArticleVersionPending = "pending"
	// ArticleVersionPublished 表示文章版本已发布。
	ArticleVersionPublished = "published"
	// ArticleVersionRejected 表示文章版本已驳回。
	ArticleVersionRejected = "rejected"
)

// Article 保存文章的当前发布投影与上下线状态。
type Article struct {
	ID         uint64 `gorm:"primaryKey;autoIncrement"`
	Title      string `gorm:"type:varchar(255);not null"`
	CategoryID uint64 `gorm:"not null;index"`
	CoverURL   string `gorm:"type:text;not null"`
	// CurrentVersionID 指向当前已发布的版本；尚未发布时为 nil。
	CurrentVersionID *uint64 `gorm:"index"`
	Version          int     `gorm:"not null;default:0"`
	// IsOnline 表示文章是否对外可见。
	IsOnline bool `gorm:"not null;default:false;index"`
	// ReadCount 是文章阅读计数。
	ReadCount           uint64     `gorm:"not null;default:0"`
	CreatedBy           uint64     `gorm:"not null"`
	CreatedByName       string     `gorm:"type:varchar(64);not null"`
	CreatedAt           time.Time  `gorm:"column:gmt_create;not null;autoCreateTime"`
	PublishedBy         *uint64    `gorm:"index"`
	PublishedByName     *string    `gorm:"type:varchar(64)"`
	PublishedAt         *time.Time `gorm:"index"`
	OnlineChangedBy     *uint64
	OnlineChangedByName *string `gorm:"type:varchar(64)"`
	// OnlineChangedAt 是最近一次上下线状态变更时间。
	OnlineChangedAt *time.Time
}

// TableName 返回文章表名。
func (Article) TableName() string { return "article" }

// ArticleVersion 保存已提交、已发布或已驳回的不可变文章快照。
type ArticleVersion struct {
	ID                   uint64    `gorm:"primaryKey;autoIncrement"`
	ArticleID            uint64    `gorm:"not null;index"`
	Version              int       `gorm:"not null"`
	Title                string    `gorm:"type:varchar(255);not null"`
	Summary              string    `gorm:"type:text;not null"`
	CategoryID           uint64    `gorm:"not null;index"`
	CoverURL             string    `gorm:"type:text;not null"`
	BodyHTML             string    `gorm:"type:longtext;not null"`
	SourceVersionID      *uint64   `gorm:"index"`
	BaseVersionID        *uint64   `gorm:"index"`
	Status               string    `gorm:"type:varchar(16);not null;index"`
	SubmittedFromDraftID uint64    `gorm:"not null;index"`
	SubmittedBy          uint64    `gorm:"not null"`
	SubmittedByName      string    `gorm:"type:varchar(64);not null"`
	SubmittedAt          time.Time `gorm:"not null;index"`
	PublishedBy          *uint64   `gorm:"index"`
	PublishedByName      *string   `gorm:"type:varchar(64)"`
	PublishedAt          *time.Time
	RejectedBy           *uint64
	RejectedByName       *string `gorm:"type:varchar(64)"`
	RejectedAt           *time.Time
	RejectReason         *string `gorm:"type:varchar(500)"`
	// PendingMarker 在 status 为 pending 时为 1，用于限制同一文章只能有一个待审核版本。
	PendingMarker *int `gorm:"->"`
}

// TableName 返回文章版本表名。
func (ArticleVersion) TableName() string { return "article_version" }

// ArticleDraft 保存可连续编辑的私有草稿快照。
type ArticleDraft struct {
	ID              uint64  `gorm:"primaryKey;autoIncrement"`
	ArticleID       *uint64 `gorm:"uniqueIndex:uk_article_draft_owner_article,priority:2;index"`
	OwnerID         uint64  `gorm:"not null;uniqueIndex:uk_article_draft_owner_article,priority:1;uniqueIndex:uk_article_draft_owner_blank,priority:1;index"`
	Title           string  `gorm:"type:varchar(255);not null"`
	Summary         string  `gorm:"type:text;not null"`
	CategoryID      *uint64 `gorm:"index"`
	CoverURL        *string `gorm:"type:text"`
	BodyHTML        string  `gorm:"type:longtext;not null"`
	SourceVersionID *uint64 `gorm:"index"`
	BaseVersionID   *uint64 `gorm:"index"`
	Revision        int     `gorm:"not null"`
	ContentSHA1     string  `gorm:"type:char(40);not null"`
	// BlankMarker 标识空白新草稿，用于限制每个所有者只能保留一个空白草稿。
	BlankMarker *int      `gorm:"->"`
	CreatedAt   time.Time `gorm:"column:gmt_create;not null;autoCreateTime"`
	UpdatedAt   time.Time `gorm:"column:gmt_modified;not null;autoUpdateTime;index"`
}

// TableName 返回文章草稿表名。
func (ArticleDraft) TableName() string { return "article_draft" }

// ArticleCategory 保存可软删除的文章分类。
type ArticleCategory struct {
	ID            uint64     `gorm:"primaryKey;autoIncrement"`
	Name          string     `gorm:"type:varchar(128);not null"`
	SortOrder     int        `gorm:"not null;default:0"`
	CreatedBy     uint64     `gorm:"not null"`
	CreatedByName string     `gorm:"type:varchar(64);not null"`
	CreatedAt     time.Time  `gorm:"column:gmt_create;not null;autoCreateTime"`
	UpdatedAt     time.Time  `gorm:"column:gmt_modified;not null;autoUpdateTime"`
	DeletedAt     *time.Time `gorm:"index"`
	// ActiveMarker 在分类未软删除时为 1，用于建立有效分类唯一约束。
	ActiveMarker *int `gorm:"->"`
}

// TableName 返回文章分类表名。
func (ArticleCategory) TableName() string { return "article_category" }
