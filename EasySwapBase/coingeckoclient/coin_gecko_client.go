package coingeckoclient

import (
	"net/http"
	"net/url"
	"time"
)

const (
    CoinGeckoBaseURL = "https://api.coingecko.com/api/v3"
    CoinGeckoProURL  = "https://pro-api.coingecko.com/api/v3"
)

type CoinGeckoClient struct {
    httpClient  *http.Client
    baseURL     string
    apiKey      string
    isProAPI    bool
}

type CoinGeckoOption func(*CoinGeckoClient)

func WithAPIKey(apiKey string) CoinGeckoOption {
    return func(c *CoinGeckoClient) {
        c.apiKey = apiKey
    }
}

func WithProAPI() CoinGeckoOption {
    return func(c *CoinGeckoClient) {
        c.isProAPI = true
        c.baseURL = CoinGeckoProURL
    }
}


func WithProxy(proxyURL *url.URL) CoinGeckoOption {
    return func(c *CoinGeckoClient) {
        c.httpClient.Transport = &http.Transport{
            Proxy: http.ProxyURL(proxyURL),
        }
    }
}

func NewCoinGeckoClient(opts ...CoinGeckoOption) *CoinGeckoClient {
    client := &CoinGeckoClient{
        httpClient: &http.Client{
            Timeout: 30 * time.Second,
        },
        baseURL: CoinGeckoBaseURL,
    }
    
    for _, opt := range opts {
        opt(client)
    }
    
    return client
}