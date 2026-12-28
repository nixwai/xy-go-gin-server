CREATE TABLE `asset_folder` (
  `id` bigint UNSIGNED NOT NULL AUTO_INCREMENT,
  `parent_id` bigint UNSIGNED NULL,
  `parent_scope` bigint UNSIGNED GENERATED ALWAYS AS (IFNULL(`parent_id`,0)) STORED,
  `name` varchar(128) COLLATE utf8mb4_bin NOT NULL,
  `owner_admin_id` bigint UNSIGNED NOT NULL,
  `creator_admin_id` bigint UNSIGNED NOT NULL,
  `deleted_at` datetime(6) NULL,
  `gmt_create` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
  `gmt_modified` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
  `active_marker` int GENERATED ALWAYS AS (IF(`deleted_at` IS NULL,1,NULL)) STORED,
  INDEX `idx_asset_folder_owner_deleted` (`owner_admin_id`, `deleted_at`),
  INDEX `idx_asset_folder_parent_deleted` (`parent_id`, `deleted_at`),
  UNIQUE INDEX `uk_asset_folder_parent_name` (`owner_admin_id`, `parent_scope`, `name`, `active_marker`),
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE `asset_image` (
  `id` bigint UNSIGNED NOT NULL AUTO_INCREMENT,
  `folder_id` bigint UNSIGNED NOT NULL,
  `owner_admin_id` bigint UNSIGNED NOT NULL,
  `creator_admin_id` bigint UNSIGNED NOT NULL,
  `original_name` varchar(255) NOT NULL,
  `storage_key` varchar(512) NOT NULL,
  `mime_type` varchar(64) NOT NULL,
  `size` int UNSIGNED NOT NULL,
  `width` int UNSIGNED NOT NULL,
  `height` int UNSIGNED NOT NULL,
  `deleted_at` datetime(6) NULL,
  `gmt_create` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),
  `gmt_modified` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
  UNIQUE INDEX `uk_asset_image_storage_key` (`storage_key`),
  INDEX `idx_asset_image_folder_deleted_created` (`folder_id`, `deleted_at`, `gmt_create`),
  INDEX `idx_asset_image_owner_deleted` (`owner_admin_id`, `deleted_at`),
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
