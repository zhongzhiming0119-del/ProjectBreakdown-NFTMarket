package coingeckoclient

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/ProjectsTask/EasySwapBase/stores/gdb/orderbookmodel/base"
	"github.com/pkg/errors"
)

func (c *CoinGeckoClient) makeRequest(ctx context.Context, endpoint string, params url.Values, result interface{}) error {
	// Build URL
	reqURL := fmt.Sprintf("%s%s", c.baseURL, endpoint)
	if params != nil {
		reqURL = fmt.Sprintf("%s?%s", reqURL, params.Encode())
	}

	// Create request
	req, err := http.NewRequestWithContext(ctx, "GET", reqURL, nil)
	if err != nil {
		return errors.Wrap(err, "failed to create request")
	}

	// Add API key if available
	if c.apiKey != "" {
		if c.isProAPI {
			req.Header.Add("X-Cg-Pro-Api-Key", c.apiKey)
		} else {
			req.Header.Add("x-cg-demo-api-key", c.apiKey)
		}
	}

	// Make request
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return errors.Wrap(err, "failed to make request")
	}
	defer resp.Body.Close()

	// Read response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return errors.Wrap(err, "failed to read response body")
	}

	// Check status code
	if resp.StatusCode != http.StatusOK {
		return errors.Errorf("coin gecko API error: %s, status: %d", string(body), resp.StatusCode)
	}

	// Parse JSON
	if err := json.Unmarshal(body, result); err != nil {
		return errors.Wrap(err, "failed to parse JSON response")
	}

	return nil
}

// GetSimplePrice gets the current price of any cryptocurrencies in any other supported currencies
func (c *CoinGeckoClient) GetSimplePrice(ctx context.Context, ids, vsCurrencies []string) (SimplePriceResponse, error) {
	params := url.Values{}
	params.Set("ids", strings.Join(ids, ","))
	params.Set("vs_currencies", strings.Join(vsCurrencies, ","))

	var response SimplePriceResponse
	err := c.makeRequest(ctx, "/simple/price", params, &response)
	return response, err
}

// GetCoinsList gets list of all supported coins id, name and symbol
func (c *CoinGeckoClient) GetCoinsList(ctx context.Context) (CoinListResponse, error) {
	params := url.Values{}
	params.Set("include_platform", "false")

	var response CoinListResponse
	err := c.makeRequest(ctx, "/coins/list", params, &response)
	return response, err
}

// GetCoinMarkets gets market data for coins
func (c *CoinGeckoClient) GetCoinMarkets(ctx context.Context, vsCurrency string, options map[string]string) (CoinMarketResponse, error) {
	params := url.Values{}
	params.Set("vs_currency", vsCurrency)

	// Add optional parameters
	for key, value := range options {
		params.Set(key, value)
	}

	var response CoinMarketResponse
	err := c.makeRequest(ctx, "/coins/markets", params, &response)
	return response, err
}

// GetNFTList gets list of NFTs
func (c *CoinGeckoClient) GetNFTList(ctx context.Context, options map[string]string) (NFTListResponse, error) {
	params := url.Values{}

	// Add optional parameters
	for key, value := range options {
		params.Set(key, value)
	}

	var response NFTListResponse
	err := c.makeRequest(ctx, "/nfts/list", params, &response)
	return response, err
}

// GetNFTData gets data for a specific NFT
func (c *CoinGeckoClient) GetNFTData(ctx context.Context, nftID string) (*base.NftData, error) {
	var response base.NftData
	err := c.makeRequest(ctx, fmt.Sprintf("/nfts/%s", nftID), nil, &response)
	return &response, err
}
