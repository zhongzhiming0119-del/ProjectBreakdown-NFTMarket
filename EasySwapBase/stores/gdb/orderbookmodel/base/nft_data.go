package base

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

type ImageType struct {
	Small   string `json:"small,omitempty"`
	Small2x string `json:"small_2x,omitempty"`
}

// Implement driver.Valuer interface for ImageType
func (i ImageType) Value() (driver.Value, error) {
	return json.Marshal(i)
}

// Implement sql.Scanner interface for ImageType
func (i *ImageType) Scan(value interface{}) error {
	if value == nil {
		return nil
	}

	bytes, ok := value.([]byte)
	if !ok {
		return fmt.Errorf("cannot scan %T into ImageType", value)
	}

	return json.Unmarshal(bytes, i)
}

type LinksType struct {
	Homepage string `json:"homepage,omitempty"`
	Twitter  string `json:"twitter,omitempty"`
	Discord  string `json:"discord,omitempty"`
}

// Implement driver.Valuer interface for LinksType
func (l LinksType) Value() (driver.Value, error) {
	return json.Marshal(l)
}

// Implement sql.Scanner interface for LinksType
func (l *LinksType) Scan(value interface{}) error {
	if value == nil {
		return nil
	}

	bytes, ok := value.([]byte)
	if !ok {
		return fmt.Errorf("cannot scan %T into LinksType", value)
	}

	return json.Unmarshal(bytes, l)
}

type Ath_dateType struct {
	NativeCurrency string `json:"native_currency,omitempty"`
	Usd            string `json:"usd,omitempty"`
}

// Implement driver.Valuer interface for Ath_dateType
func (a Ath_dateType) Value() (driver.Value, error) {
	return json.Marshal(a)
}

// Implement sql.Scanner interface for Ath_dateType
func (a *Ath_dateType) Scan(value interface{}) error {
	if value == nil {
		return nil
	}

	bytes, ok := value.([]byte)
	if !ok {
		return fmt.Errorf("cannot scan %T into Ath_dateType", value)
	}

	return json.Unmarshal(bytes, a)
}

type PriceType struct {
	NativeCurrency float64 `json:"native_currency,omitempty"`
	Usd            float64 `json:"usd,omitempty"`
}

// Implement driver.Valuer interface for PriceType
func (p PriceType) Value() (driver.Value, error) {
	return json.Marshal(p)
}

// Implement sql.Scanner interface for PriceType
func (p *PriceType) Scan(value interface{}) error {
	if value == nil {
		return nil
	}

	bytes, ok := value.([]byte)
	if !ok {
		return fmt.Errorf("cannot scan %T into PriceType", value)
	}

	return json.Unmarshal(bytes, p)
}

type FlexibleInt int

func (fi *FlexibleInt) UnmarshalJSON(data []byte) error {
	// Handle null case
	if string(data) == "null" {
		*fi = 0 // or whatever default value you prefer
		return nil
	}

	var v interface{}
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}

	switch val := v.(type) {
	case float64:
		*fi = FlexibleInt(val)
	case int:
		*fi = FlexibleInt(val)
	case int64:
		*fi = FlexibleInt(val)
	case nil:
		*fi = 0 // Handle null case explicitly
	default:
		return fmt.Errorf("cannot unmarshal %T into FlexibleInt", val)
	}
	return nil
}

// Implement json.Marshaler interface for FlexibleInt
func (fi FlexibleInt) MarshalJSON() ([]byte, error) {
	return json.Marshal(int(fi))
}

// Implement driver.Valuer interface for FlexibleInt
func (fi FlexibleInt) Value() (driver.Value, error) {
	return json.Marshal(fi)
}

// Implement sql.Scanner interface for FlexibleInt
func (fi *FlexibleInt) Scan(value interface{}) error {
	if value == nil {
		*fi = 0
		return nil
	}

	switch val := value.(type) {
	case int64:
		*fi = FlexibleInt(val)
	case int:
		*fi = FlexibleInt(val)
	case float64:
		*fi = FlexibleInt(val)
	case []byte:
		var temp int
		if err := json.Unmarshal(val, &temp); err != nil {
			return err
		}
		*fi = FlexibleInt(temp)
	case string:
		var temp int
		if err := json.Unmarshal([]byte(val), &temp); err != nil {
			return err
		}
		*fi = FlexibleInt(temp)
	default:
		return fmt.Errorf("cannot scan %T into FlexibleInt", value)
	}

	return nil
}

type NftData struct {
	Id                                         string       `gorm:"column:id;primary_key" json:"id,omitempty"`
	WebSlug                                    string       `gorm:"column:web_slug" json:"web_slug,omitempty"`
	ContractAddress                            string       `gorm:"column:contract_address" json:"contract_address,omitempty"`
	AssetPlatformId                            string       `gorm:"column:asset_platform_id" json:"asset_platform_id,omitempty"`
	Name                                       string       `gorm:"column:name" json:"name,omitempty"`
	Symbol                                     string       `gorm:"column:symbol" json:"symbol,omitempty"`
	Image                                      ImageType    `gorm:"column:image;type:json" json:"image,omitempty"`
	BannerImage                                string       `gorm:"column:banner_image" json:"banner_image,omitempty"`
	Description                                string       `gorm:"column:description" json:"description,omitempty"`
	NativeCurrency                             string       `gorm:"column:native_currency" json:"native_currency,omitempty"`
	NativeCurrencySymbol                       string       `gorm:"column:native_currency_symbol" json:"native_currency_symbol,omitempty"`
	MarketCapRank                              FlexibleInt  `gorm:"column:market_cap_rank" json:"market_cap_rank,omitempty"`
	FloorPrice                                 PriceType    `gorm:"column:floor_price;type:json" json:"floor_price,omitempty"`
	MarketCap                                  PriceType    `gorm:"column:market_cap;type:json" json:"market_cap,omitempty"`
	Volume24h                                  PriceType    `gorm:"column:volume_24h;type:json" json:"volume_24h,omitempty"`
	FloorPriceInUsd24hPercentageChange         float64      `gorm:"column:web_slug" json:"floor_price_in_usd_24h_percentage_change,omitempty"`
	FloorPrice24hPercentageChange              PriceType    `gorm:"column:floor_price_24h_percentage_change;type:json" json:"floor_price_24h_percentage_change,omitempty"`
	MarketCap24hPercentageChange               PriceType    `gorm:"column:market_cap_24h_percentage_change;type:json" json:"market_cap_24h_percentage_change,omitempty"`
	Volume24hPercentageChange                  PriceType    `gorm:"column:volume_24h_percentage_change;type:json" json:"volume_24h_percentage_change,omitempty"`
	NumberOfUniqueAddresses                    FlexibleInt  `gorm:"column:number_of_unique_addresses" json:"number_of_unique_addresses,omitempty"`
	NumberOfUniqueAddresses24hPercentageChange float64      `gorm:"column:number_of_unique_addresses_24h_percentage_change" json:"number_of_unique_addresses_24h_percentage_change,omitempty"`
	VolumeInUsd24hPercentageChange             float64      `gorm:"column:volume_in_usd_24h_percentage_change" json:"volume_in_usd_24h_percentage_change,omitempty"`
	TotalSupply                                FlexibleInt  `gorm:"column:total_supply" json:"total_supply,omitempty"`
	OneDaySales                                FlexibleInt  `gorm:"column:one_day_sales" json:"one_day_sales,omitempty"`
	OneDaySales24hPercentageChange             FlexibleInt  `gorm:"column:one_day_sales_24h_percentage_change" json:"one_day_sales_24h_percentage_change,omitempty"`
	OneDayAverageSalePrice                     float64      `gorm:"column:one_day_average_sale_price" json:"one_day_average_sale_price,omitempty"`
	OneDayAverageSalePrice24hPercentageChange  float64      `gorm:"column:one_day_average_sale_price_24h_percentage_change" json:"one_day_average_sale_price_24h_percentage_change,omitempty"`
	Links                                      LinksType    `gorm:"column:links;type:json" json:"links,omitempty"`
	FloorPrice7dPercentageChange               PriceType    `gorm:"column:floor_price_7d_percentage_change;type:json" json:"floor_price_7d_percentage_change,omitempty"`
	FloorPrice14dPercentageChange              PriceType    `gorm:"column:floor_price_14d_percentage_change;type:json" json:"floor_price_14d_percentage_change,omitempty"`
	FloorPrice30dPercentageChange              PriceType    `gorm:"column:floor_price_30d_percentage_change;type:json" json:"floor_price_30d_percentage_change,omitempty"`
	FloorPrice60dPercentageChange              PriceType    `gorm:"column:floor_price_60d_percentage_change;type:json" json:"floor_price_60d_percentage_change,omitempty"`
	FloorPrice1yPercentageChange               PriceType    `gorm:"column:floor_price_1y_percentage_change;type:json" json:"floor_price_1y_percentage_change,omitempty"`
	UserFavoritesCount                         FlexibleInt  `gorm:"column:user_favorites_count" json:"user_favorites_count,omitempty"`
	Ath                                        PriceType    `gorm:"column:ath;type:json" json:"ath,omitempty"`
	AthChangePercentage                        PriceType    `gorm:"column:ath_change_percentage;type:json" json:"ath_change_percentage,omitempty"`
	AthDate                                    Ath_dateType `gorm:"column:ath_date;type:json" json:"ath_date,omitempty"`
	CreateTime                                 int64        `json:"create_time" gorm:"column:create_time;type:bigint(20);autoCreateTime:milli;comment:创建时间"` // 创建时间
	UpdateTime                                 int64        `json:"update_time" gorm:"column:update_time;type:bigint(20);autoUpdateTime:milli;comment:更新时间"` // 更新时间
}

func NftDataTableName() string {
	return "ob_nft_datas"
}
