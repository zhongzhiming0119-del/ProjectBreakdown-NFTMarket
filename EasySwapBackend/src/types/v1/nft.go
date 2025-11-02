package types

type NftInfo struct {
	ID              string `json:"id"`
	ContractAddress string `json:"contract_address"`
	Name            string `json:"name"`
	AssetPlatformId string `json:"asset_platform_id"`
	Symbol          string `json:"symbol"`
}
