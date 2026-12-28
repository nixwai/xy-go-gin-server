package config_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestMigrationsFollowNestLogicalSchema 验证四份迁移包含管理员、会话、审计、菜单、文章和资源库的关键表、字段与索引，排除旧 session 表，并确认菜单使用 order 而非 sort_order。
func TestMigrationsFollowNestLogicalSchema(t *testing.T) {
	root := filepath.Join("..", "..", "migrations")
	content := ""
	for _, name := range []string{
		"000001_create_admin_rbac_audit.up.sql",
		"000002_create_user_session.up.sql",
		"000003_create_article.up.sql",
		"000004_create_asset.up.sql",
	} {
		data, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			t.Fatal(err)
		}
		content += string(data)
	}
	for _, required := range []string{
		"CREATE TABLE `admin`", "`password_salt` varchar(32) NOT NULL",
		"CREATE TABLE `admin_session`", "CREATE TABLE `user_session`",
		"CREATE TABLE `audit_log`", "`target_id` varchar(64) NULL",
		"CREATE TABLE `menu`", "`order` int NOT NULL",
		"CREATE TABLE `article_category`", "`gmt_create` datetime(3)",
		"CREATE TABLE `article`", "CREATE TABLE `article_version`", "CREATE TABLE `article_draft`",
		"CREATE TABLE `asset_folder`", "CREATE TABLE `asset_image`", "`size` int UNSIGNED NOT NULL",
		"`uk_admin_role_assignment_admin_id_role_id`",
		"`uk_role_permission_assignment_role_id_permission_id`",
	} {
		if !strings.Contains(content, required) {
			t.Fatalf("migration schema missing %q", required)
		}
	}
	if strings.Contains(content, "CREATE TABLE `session`") {
		t.Fatal("legacy unified session table must not exist")
	}
	if strings.Contains(content, "CREATE TABLE `menu` (\n  `id` bigint UNSIGNED NOT NULL AUTO_INCREMENT,\n  `menu_key` varchar(128) NOT NULL,\n  `parent_key` varchar(128) NULL,\n  `title` varchar(128) NOT NULL,\n  `path` varchar(255) NOT NULL,\n  `sort_order`") {
		t.Fatal("menu must use the Nest order column")
	}
}
