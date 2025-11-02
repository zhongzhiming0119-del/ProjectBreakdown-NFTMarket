package dao

import (
	"context"
	"time"

	"github.com/ProjectsTask/EasySwapBase/stores/gdb/orderbookmodel/base"
	"gorm.io/gorm/clause"
)

/**
 * QueryNfts 查询NFT列表
 *
 * @param ctx 上下文
 * @param name NFT名称（可选)
 * @param assetPlatformId 资产平台ID（可选）
 * @param page 页码
 * @param pageSize 每页数量
 * @return NFT列表
 */
func (d *Dao) QueryNftsPage(ctx context.Context, name string, assetPlatformId string, page int, pageSize int) ([]base.Nft, error) {
	var nfts []base.Nft
	query := d.DB.WithContext(ctx).Table(base.NftTableName())
	if name != "" {
		query = query.Where("name like ?", "%"+name+"%")
	}
	if assetPlatformId != "" {
		query = query.Where("asset_platform_id = ?", assetPlatformId)
	}
	var offset int = 0
	var limit int = 20
	if page > 0 && pageSize > 0 {
		offset = (page - 1) * pageSize
		limit = pageSize
	}
	err := query.Offset(offset).Limit(limit).Find(&nfts).Error

	return nfts, err
}

/**
 * SearchNfts 查询NFT列表
 *
 * @param ctx 上下文
 * @param queryStr 查询字符串(名称、资产平台ID、符号)
 * @return NFT列表
 */
func (d *Dao) SearchNfts(ctx context.Context, queryStr string) ([]base.Nft, error) {
	var nfts []base.Nft
	query := d.DB.WithContext(ctx).Table(base.NftTableName())
	if queryStr != "" {
		query = query.Where("name like ?", "%"+queryStr+"%").
			Or("asset_platform_id like ?", "%"+queryStr+"%").
			Or("symbol like ?", "%"+queryStr+"%")
	}

	err := query.Offset(0).Limit(20).Find(&nfts).Error

	return nfts, err
}

// UpsertNfts 批量插入或更新NFT信息
func (d *Dao) UpsertNfts(ctx context.Context, nfts []*base.Nft) error {
	db := d.DB.WithContext(ctx).Table(base.NftTableName())
	err := db.Clauses(clause.OnConflict{
		// Specify columns to check for conflict (usually primary key or unique index)
		Columns: []clause.Column{{Name: "id"}},
		// Define what to do on conflict - update specific fields
		DoUpdates: clause.AssignmentColumns([]string{"contract_address", "name", "asset_platform_id", "symbol", "update_time"}),
	}).Create(&nfts).Error
	return err
}

// 获取NFTData信息
func (d *Dao) GetNftData(ctx context.Context, nftId string) (*base.NftData, error) {
	nftData := &base.NftData{}
	err := d.DB.WithContext(ctx).Table(base.NftDataTableName()).Where("id = ?", nftId).First(nftData).Error
	if err != nil {
		return nftData, err
	}
	return nftData, nil
}

// 插入或更新NFTData信息
func (d *Dao) SaveNftData(ctx context.Context, nftData *base.NftData) error {
	nftData.CreateTime = time.Now().UnixMilli()
	nftData.UpdateTime = time.Now().UnixMilli()
	return d.DB.WithContext(ctx).Table(base.NftDataTableName()).Save(nftData).Error

}
