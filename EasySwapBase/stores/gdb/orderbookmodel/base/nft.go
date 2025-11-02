package base

type Nft struct {
	Id              string `gorm:"column:id;primary_key" json:"id"`                                                         // 代币id
	ContractAddress string `gorm:"column:contract_address;NOT NULL" json:"contract_address"`                                // 代币合约地址
	Name            string `gorm:"column:name" json:"name"`                                                                 // 名称
	AssetPlatformId string `gorm:"column:asset_platform_id;NOT NULL" json:"asset_platform_id"`                              // 资产平台ID，如ethereum
	Symbol          string `gorm:"column:symbol" json:"symbol"`                                                             // 符号
	CreateTime      int64  `json:"create_time" gorm:"column:create_time;type:bigint(20);autoCreateTime:milli;comment:创建时间"` // 创建时间
	UpdateTime      int64  `json:"update_time" gorm:"column:update_time;type:bigint(20);autoUpdateTime:milli;comment:更新时间"` // 更新时间
}

func NftTableName() string {
	return "ob_nfts"
}
