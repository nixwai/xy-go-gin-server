package model

import "time"

const (
	ArticleVersionPending   = "pending"
	ArticleVersionPublished = "published"
	ArticleVersionRejected  = "rejected"
)

// Article stores the current published projection and online state of an article.
type Article struct {
	ID                  uint64     `gorm:"primaryKey;autoIncrement"`
	Title               string     `gorm:"type:varchar(255);not null"`
	CategoryID          uint64     `gorm:"not null;index"`
	CoverURL            string     `gorm:"type:text;not null"`
	CurrentVersionID    *uint64    `gorm:"index"`
	Version             int        `gorm:"not null;default:0"`
	IsOnline            bool       `gorm:"not null;default:false;index"`
	ReadCount           uint64     `gorm:"not null;default:0"`
	CreatedBy           uint64     `gorm:"not null"`
	CreatedByName       string     `gorm:"type:varchar(64);not null"`
	CreatedAt           time.Time  `gorm:"not null;autoCreateTime"`
	UpdatedAt           time.Time  `gorm:"not null;autoUpdateTime"`
	PublishedBy         *uint64    `gorm:"index"`
	PublishedByName     *string    `gorm:"type:varchar(64)"`
	PublishedAt         *time.Time `gorm:"index"`
	OnlineChangedBy     *uint64
	OnlineChangedByName *string `gorm:"type:varchar(64)"`
	OnlineChangedAt     *time.Time
}

// TableName returns the singular article table name.
func (Article) TableName() string { return "article" }

// ArticleVersion stores an immutable submitted, published, or rejected snapshot.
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
	RejectReason         *string   `gorm:"type:varchar(500)"`
	CreatedAt            time.Time `gorm:"not null;autoCreateTime"`
	UpdatedAt            time.Time `gorm:"not null;autoUpdateTime"`
}

// TableName returns the singular article version table name.
func (ArticleVersion) TableName() string { return "article_version" }

// ArticleDraft stores a private, continuously editable snapshot.
type ArticleDraft struct {
	ID              uint64    `gorm:"primaryKey;autoIncrement"`
	ArticleID       *uint64   `gorm:"uniqueIndex:uk_article_draft_owner_article,priority:2;index"`
	OwnerID         uint64    `gorm:"not null;uniqueIndex:uk_article_draft_owner_article,priority:1;uniqueIndex:uk_article_draft_owner_blank,priority:1;index"`
	Title           string    `gorm:"type:varchar(255);not null"`
	Summary         string    `gorm:"type:text;not null"`
	CategoryID      *uint64   `gorm:"index"`
	CoverURL        *string   `gorm:"type:text"`
	BodyHTML        string    `gorm:"type:longtext;not null"`
	SourceVersionID *uint64   `gorm:"index"`
	BaseVersionID   *uint64   `gorm:"index"`
	Revision        int       `gorm:"not null"`
	ContentSHA1     string    `gorm:"type:char(40);not null"`
	BlankMarker     *int      `gorm:"->;uniqueIndex:uk_article_draft_owner_blank,priority:2"`
	CreatedAt       time.Time `gorm:"not null;autoCreateTime"`
	UpdatedAt       time.Time `gorm:"not null;autoUpdateTime;index"`
}

// TableName returns the singular article draft table name.
func (ArticleDraft) TableName() string { return "article_draft" }

// ArticleCategory stores a soft-deletable article category.
type ArticleCategory struct {
	ID            uint64     `gorm:"primaryKey;autoIncrement"`
	Name          string     `gorm:"type:varchar(128);not null"`
	SortOrder     int        `gorm:"not null;default:0"`
	CreatedBy     uint64     `gorm:"not null"`
	CreatedByName string     `gorm:"type:varchar(64);not null"`
	CreatedAt     time.Time  `gorm:"not null;autoCreateTime;index"`
	UpdatedAt     time.Time  `gorm:"not null;autoUpdateTime"`
	DeletedAt     *time.Time `gorm:"index"`
	ActiveMarker  *int       `gorm:"->;uniqueIndex:uk_article_category_active_name,priority:2"`
}

// TableName returns the singular article category table name.
func (ArticleCategory) TableName() string { return "article_category" }
