package service

import (
	"context"
	//"encoding/json"
	"log"
	"strconv"
	"time"

	"github.com/ProjectsTask/EasySwapBackend/src/service/svc"
	"github.com/ProjectsTask/EasySwapBackend/src/types/v1"
	"github.com/ProjectsTask/EasySwapBase/coingeckoclient"
	"github.com/ProjectsTask/EasySwapBase/stores/gdb/orderbookmodel/base"
	"github.com/pkg/errors"
)

func SyncNftsFromCoingecko(ctx context.Context, svcCtx *svc.ServerCtx) (int, error) {
	perPage := 250
	page := 1
	total := 0
	for i := 0; i < 100; i++ {
		nftList, count, err := syncNftsFromCoingeckoByPage(ctx, svcCtx, perPage, page)
		if err != nil {
			return total, err
		}
		log.Printf("Synced %d NFTs from CoinGecko on page %d", count, page)
		if len(nftList) < perPage {
			break
		}
		total += count
		page++

		time.Sleep(10 * time.Second)
	}
	return total, nil
}

func syncNftsFromCoingeckoByPage(ctx context.Context, svcCtx *svc.ServerCtx, perPage, page int) (coingeckoclient.NFTListResponse, int, error) {
	// Get NFT list from CoinGecko
	options := map[string]string{
		"per_page": strconv.Itoa(perPage),
		"page":     strconv.Itoa(page),
	}

	nftList, err := svcCtx.CckClient.GetNFTList(ctx, options)
	if err != nil {
		return nftList, 0, errors.Wrap(err, "failed to fetch NFT list from CoinGecko")
	}
	// fmtJson, err := json.Marshal(nftList)
	// if err != nil {
	// 	log.Println("NFT list:", string(fmtJson))
	// }

	// Convert CoinGecko NFT data to your internal format
	var nfts []*base.Nft
	for _, nftData := range nftList {
		nft := &base.Nft{
			Id:              nftData.ID,
			ContractAddress: nftData.ContractAddress,
			AssetPlatformId: nftData.AssetPlatformID,
			Name:            nftData.Name,
			Symbol:          nftData.Symbol,
			// Map other fields as needed
			CreateTime: time.Now().UnixMilli(),
			UpdateTime: time.Now().UnixMilli(),
		}
		nfts = append(nfts, nft)
	}

	// Upsert NFTs to database
	if err := svcCtx.Dao.UpsertNfts(ctx, nfts); err != nil {
		return nftList, 0, errors.Wrap(err, "failed to upsert NFTs")
	}
	return nftList, len(nftList), nil
}

func SearchNfts(ctx context.Context, svcCtx *svc.ServerCtx, query string) ([]types.NftInfo, error) {
	nfts, err := svcCtx.Dao.SearchNfts(ctx, query)
	if err != nil {
		return nil, errors.Wrap(err, "failed to search NFTs")
	}
	result := make([]types.NftInfo, 0, len(nfts))
	for _, nft := range nfts {
		nftItem := types.NftInfo{
			ID:              nft.Id,
			ContractAddress: nft.ContractAddress,
			Name:            nft.Name,
			AssetPlatformId: nft.AssetPlatformId,
			Symbol:          nft.Symbol,
		}
		result = append(result, nftItem)
	}

	return result, nil
}

func GetNftData(ctx context.Context, svcCtx *svc.ServerCtx, nftId string) (*base.NftData, error) {
	return svcCtx.Dao.GetNftData(ctx, nftId)
}

// syncNftDataFromCoingecko 同步单个NFT的详细数据从CoinGecko
func SyncNftDataFromCoingecko(ctx context.Context, svcCtx *svc.ServerCtx, nftId string) (*base.NftData, error) {
	// Get NFT data from CoinGecko
	if (nftId == "") {
		return nil, errors.New("nftId cannot be empty")
	}

	nftData, err := svcCtx.CckClient.GetNFTData(ctx, nftId)
	if err != nil {
		return nftData, errors.Wrap(err, "failed to fetch NFT Data from CoinGecko")
	}


	// Upsert NFTs to database
	if err := svcCtx.Dao.SaveNftData(ctx, nftData); err != nil {
		return nftData, errors.Wrap(err, "failed to upsert NFTs")
	}
	return nftData, nil
}