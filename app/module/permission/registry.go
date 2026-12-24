package permission

// RegisteredDefinitions returns the complete code-owned permission catalog.
func RegisteredDefinitions() []Definition {
	return []Definition{
		{Code: "system.user.read", Name: "查看用户", Description: "查看微信用户列表和公开资料", Category: "system.user", IsAssignable: true},
		{Code: "system.user.update", Name: "编辑用户", Description: "更新微信用户展示资料和启用状态", Category: "system.user", IsAssignable: true},
		{Code: "system.audit.read", Name: "查看审计", Description: "查看管理员变更审计", Category: "system.audit", IsAssignable: true},
		{Code: "asset.folder.all", Name: "全局素材管理", Description: "查看其他拥有者的素材文件夹，并允许跨拥有者操作", Category: "asset", IsAssignable: true},
		{Code: "asset.folder.read", Name: "查看文件夹", Description: "查看自己拥有的素材文件夹", Category: "asset", IsAssignable: true},
		{Code: "asset.folder.create", Name: "创建文件夹", Description: "创建素材文件夹", Category: "asset", IsAssignable: true},
		{Code: "asset.folder.update", Name: "编辑文件夹", Description: "重命名素材文件夹", Category: "asset", IsAssignable: true},
		{Code: "asset.folder.delete", Name: "删除文件夹", Description: "删除素材文件夹及其直属图片", Category: "asset", IsAssignable: true},
		{Code: "asset.image.read", Name: "查看素材图片", Description: "查看当前文件夹直属的素材图片", Category: "asset", IsAssignable: true},
		{Code: "asset.image.upload", Name: "上传素材图片", Description: "向有权访问的素材文件夹上传图片", Category: "asset", IsAssignable: true},
		{Code: "asset.image.update", Name: "编辑素材图片", Description: "重命名有权访问的素材图片", Category: "asset", IsAssignable: true},
		{Code: "asset.image.delete", Name: "删除素材图片", Description: "删除有权访问的素材图片", Category: "asset", IsAssignable: true},
		{Code: "asset.image.move", Name: "移动素材图片", Description: "调整有权访问的素材图片所属文件夹", Category: "asset", IsAssignable: true},
		{Code: "article.category.read", Name: "查看文章分类", Description: "查询公共文章分类", Category: "article.category", IsAssignable: true},
		{Code: "article.category.create", Name: "创建文章分类", Description: "新增公共文章分类", Category: "article.category", IsAssignable: true},
		{Code: "article.category.update", Name: "编辑文章分类", Description: "编辑公共文章分类名称与排序", Category: "article.category", IsAssignable: true},
		{Code: "article.category.delete", Name: "删除文章分类", Description: "删除没有当前文章、草稿或待审核版本引用的分类", Category: "article.category", IsAssignable: true},
		{Code: "article.read", Name: "查看文章", Description: "查询文章、历史版本、待审核列表及审核预览", Category: "article", IsAssignable: true},
		{Code: "article.edit", Name: "编辑文章", Description: "编辑公共文章、维护本人草稿、提交审核并上传文章图片", Category: "article", IsAssignable: true},
		{Code: "article.publish", Name: "审核发布文章", Description: "审核发布或驳回待审核文章版本", Category: "article", IsAssignable: true},
		{Code: "article.status", Name: "文章上下架", Description: "切换文章上下架状态且不生成新版本", Category: "article", IsAssignable: true},
	}
}
