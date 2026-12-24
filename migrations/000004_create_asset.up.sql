CREATE TABLE `asset_folder` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `parent_id` bigint unsigned DEFAULT NULL,
  `parent_scope` bigint unsigned GENERATED ALWAYS AS (IFNULL(`parent_id`, 0)) STORED,
  `name` varchar(128) COLLATE utf8mb4_bin NOT NULL,
  `owner_admin_id` bigint unsigned NOT NULL,
  `creator_admin_id` bigint unsigned NOT NULL,
  `deleted_at` datetime(6) DEFAULT NULL,
  `gmt_create` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
  `gmt_modified` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
  `active_marker` int GENERATED ALWAYS AS (IF(`deleted_at` IS NULL, 1, NULL)) STORED,
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_asset_folder_parent_name` (`owner_admin_id`, `parent_scope`, `name`, `active_marker`),
  KEY `idx_asset_folder_owner_deleted` (`owner_admin_id`, `deleted_at`),
  KEY `idx_asset_folder_parent_deleted` (`parent_id`, `deleted_at`)
) ENGINE=InnoDB;

CREATE TABLE `asset_image` (
  `id` bigint unsigned NOT NULL AUTO_INCREMENT,
  `folder_id` bigint unsigned NOT NULL,
  `owner_admin_id` bigint unsigned NOT NULL,
  `creator_admin_id` bigint unsigned NOT NULL,
  `original_name` varchar(255) NOT NULL,
  `storage_key` varchar(512) NOT NULL,
  `mime_type` varchar(64) NOT NULL,
  `size` bigint unsigned NOT NULL,
  `width` int unsigned NOT NULL,
  `height` int unsigned NOT NULL,
  `deleted_at` datetime(6) DEFAULT NULL,
  `gmt_create` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
  `gmt_modified` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_asset_image_storage_key` (`storage_key`),
  KEY `idx_asset_image_folder_deleted_created` (`folder_id`, `deleted_at`, `gmt_create`),
  KEY `idx_asset_image_owner_deleted` (`owner_admin_id`, `deleted_at`)
) ENGINE=InnoDB;