-- easyswap.ob_nft_datas definition

CREATE TABLE `ob_nft_datas` (
  `id` varchar(255) COLLATE utf8mb4_unicode_ci NOT NULL COMMENT 'Field: id',
  `web_slug` varchar(255) COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT 'Field: web_slug',
  `contract_address` varchar(255) COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT 'Field: contract_address',
  `asset_platform_id` varchar(255) COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT 'Field: asset_platform_id',
  `name` varchar(255) COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT 'Field: name',
  `symbol` varchar(255) COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT 'Field: symbol',
  `image` json DEFAULT NULL COMMENT 'Reference to image_table',
  `banner_image` varchar(255) COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT 'Field: banner_image',
  `description` varchar(1000) COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT 'Field: description',
  `native_currency` varchar(255) COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT 'Field: native_currency',
  `native_currency_symbol` varchar(255) COLLATE utf8mb4_unicode_ci DEFAULT NULL COMMENT 'Field: native_currency_symbol',
  `market_cap_rank` int DEFAULT NULL COMMENT 'Field: market_cap_rank',
  `floor_price` json DEFAULT NULL COMMENT 'Reference to floor_price_table',
  `market_cap` json DEFAULT NULL COMMENT 'Reference to market_cap_table',
  `volume_24h` json DEFAULT NULL COMMENT 'Reference to volume_24h_table',
  `floor_price_in_usd_24h_percentage_change` decimal(10,2) DEFAULT NULL COMMENT 'Field: floor_price_in_usd_24h_percentage_change',
  `floor_price_24h_percentage_change` json DEFAULT NULL COMMENT 'Reference to floor_price_24h_percentage_change_table',
  `market_cap_24h_percentage_change` json DEFAULT NULL COMMENT 'Reference to market_cap_24h_percentage_change_table',
  `volume_24h_percentage_change` json DEFAULT NULL COMMENT 'Reference to volume_24h_percentage_change_table',
  `number_of_unique_addresses` int DEFAULT NULL COMMENT 'Field: number_of_unique_addresses',
  `number_of_unique_addresses_24h_percentage_change` decimal(10,2) DEFAULT NULL COMMENT 'Field: number_of_unique_addresses_24h_percentage_change',
  `volume_in_usd_24h_percentage_change` decimal(10,2) DEFAULT NULL COMMENT 'Field: volume_in_usd_24h_percentage_change',
  `total_supply` int DEFAULT NULL COMMENT 'Field: total_supply',
  `one_day_sales` int DEFAULT NULL COMMENT 'Field: one_day_sales',
  `one_day_sales_24h_percentage_change` int DEFAULT NULL COMMENT 'Field: one_day_sales_24h_percentage_change',
  `one_day_average_sale_price` decimal(10,2) DEFAULT NULL COMMENT 'Field: one_day_average_sale_price',
  `one_day_average_sale_price_24h_percentage_change` decimal(10,2) DEFAULT NULL COMMENT 'Field: one_day_average_sale_price_24h_percentage_change',
  `links` json DEFAULT NULL COMMENT 'Reference to links_table',
  `floor_price_7d_percentage_change` json DEFAULT NULL COMMENT 'Reference to floor_price_7d_percentage_change_table',
  `floor_price_14d_percentage_change` json DEFAULT NULL COMMENT 'Reference to floor_price_14d_percentage_change_table',
  `floor_price_30d_percentage_change` json DEFAULT NULL COMMENT 'Reference to floor_price_30d_percentage_change_table',
  `floor_price_60d_percentage_change` json DEFAULT NULL COMMENT 'Reference to floor_price_60d_percentage_change_table',
  `floor_price_1y_percentage_change` json DEFAULT NULL COMMENT 'Reference to floor_price_1y_percentage_change_table',
  `user_favorites_count` int DEFAULT NULL COMMENT 'Field: user_favorites_count',
  `ath` json DEFAULT NULL COMMENT 'Reference to ath_table',
  `ath_change_percentage` json DEFAULT NULL COMMENT 'Reference to ath_change_percentage_table',
  `ath_date` json DEFAULT NULL COMMENT 'Reference to ath_date_table',
  `create_time` bigint DEFAULT NULL,
  `update_time` bigint DEFAULT NULL,
  PRIMARY KEY (`id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- easyswap.ob_nfts definition

CREATE TABLE `ob_nfts` (
  `id` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '代币id',
  `contract_address` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '代币合约地址',
  `name` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci DEFAULT NULL COMMENT '名称',
  `asset_platform_id` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT '资产平台ID，如ethereum',
  `symbol` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci DEFAULT NULL COMMENT '符号',
  `create_time` bigint DEFAULT NULL COMMENT '创建时间',
  `update_time` bigint DEFAULT NULL COMMENT '更新时间',
  PRIMARY KEY (`id`),
  KEY `idx_contract_address` (`contract_address`),
  KEY `idx_asset_platform_id` (`asset_platform_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='NFT代币';

-- easyswap.ob_user_selected_nfts definition

CREATE TABLE `ob_user_selected_nfts` (
  `id` bigint NOT NULL AUTO_INCREMENT COMMENT '主键',
  `user_id` bigint NOT NULL COMMENT '用户id',
  `nft_id` varchar(100) CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NOT NULL COMMENT 'NFT代币id',
  `create_time` bigint DEFAULT NULL COMMENT '创建时间',
  `update_time` bigint DEFAULT NULL COMMENT '更新时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uniq_user_id_ntf_id` (`user_id`,`nft_id`) USING BTREE
) ENGINE=InnoDB AUTO_INCREMENT=8 DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='用户自选NFT代币';