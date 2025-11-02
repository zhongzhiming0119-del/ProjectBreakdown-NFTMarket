package coingeckoclient

type SimplePriceResponse map[string]map[string]float64

type CoinListResponse []struct {
    ID     string `json:"id"`
    Symbol string `json:"symbol"`
    Name   string `json:"name"`
}

type CoinMarketResponse []struct {
    ID                       string  `json:"id"`
    Symbol                   string  `json:"symbol"`
    Name                     string  `json:"name"`
    Image                    string  `json:"image"`
    CurrentPrice             float64 `json:"current_price"`
    MarketCap                float64 `json:"market_cap"`
    MarketCapRank            int     `json:"market_cap_rank"`
    FullyDilutedValuation    float64 `json:"fully_diluted_valuation"`
    TotalVolume              float64 `json:"total_volume"`
    High24h                  float64 `json:"high_24h"`
    Low24h                   float64 `json:"low_24h"`
    PriceChange24h           float64 `json:"price_change_24h"`
    PriceChangePercentage24h float64 `json:"price_change_percentage_24h"`
    MarketCapChange24h       float64 `json:"market_cap_change_24h"`
    MarketCapChangePercentage24h float64 `json:"market_cap_change_percentage_24h"`
    CirculatingSupply        float64 `json:"circulating_supply"`
    TotalSupply              float64 `json:"total_supply"`
    MaxSupply                float64 `json:"max_supply"`
    Ath                      float64 `json:"ath"`
    AthChangePercentage      float64 `json:"ath_change_percentage"`
    AthDate                  string  `json:"ath_date"`
    LastUpdated              string  `json:"last_updated"`
}

type NFTListResponse []struct {
    ID               string  `json:"id"`
    ContractAddress  string  `json:"contract_address"`
    AssetPlatformID  string  `json:"asset_platform_id"`
    Name             string  `json:"name"`
    Symbol           string  `json:"symbol"`
    Image            map[string]string `json:"image"`
    Description      string  `json:"description"`
    NativeCurrency   string  `json:"native_currency"`
    FloorsPriceUSD   float64 `json:"floor_price_usd"`
    FloorsPriceNative float64 `json:"floor_price_native"`
    MarketCapUSD     float64 `json:"market_cap_usd"`
    Volume24hUSD     float64 `json:"volume_24h_usd"`
    Volume24hNative  float64 `json:"volume_24h_native"`
    BestOfferUSD     float64 `json:"best_offer_usd"`
    BestOfferNative  float64 `json:"best_offer_native"`
    NumberOfOwners   int     `json:"number_of_owners"`
    TotalSupply      int     `json:"total_supply"`
    OneDaySalesChange float64 `json:"one_day_sales_change"`
    OneDayVolumeChange float64 `json:"one_day_volume_change"`
    OneDayFloorPriceChange float64 `json:"one_day_floor_price_change"`
}

