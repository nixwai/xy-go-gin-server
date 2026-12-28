package content

import (
	"bytes"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"strconv"

	"github.com/nixwai/xy-go-gin-server/app/module/article/contract"
)

// HashArticleContent returns the stable content fingerprint used for draft conflict detection.
func HashArticleContent(content contract.ArticleContent) string { return hashContent(content) }
func hashContent(content contract.ArticleContent) string {
	var category any
	if content.CategoryID != nil {
		category = strconv.FormatUint(*content.CategoryID, 10)
	}
	var cover any
	if content.CoverURL != nil {
		cover = *content.CoverURL
	}
	payload := []any{content.Title, content.Summary, category, cover, content.BodyHTML}
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	_ = encoder.Encode(payload)
	raw := bytes.TrimSuffix(buffer.Bytes(), []byte{'\n'})
	digest := sha1.Sum(raw)
	return hex.EncodeToString(digest[:])
}
