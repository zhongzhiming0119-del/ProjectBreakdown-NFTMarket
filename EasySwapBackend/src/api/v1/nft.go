package v1

import (
	"fmt"

	"github.com/ProjectsTask/EasySwapBase/errcode"
	"github.com/ProjectsTask/EasySwapBase/xhttp"
	"github.com/gin-gonic/gin"

	"github.com/ProjectsTask/EasySwapBackend/src/service/svc"
	"github.com/ProjectsTask/EasySwapBackend/src/service/v1"
)

// SyncNftsHandler 同步CoinGecko的NFT数据
func SyncNftsHandler(svcCtx *svc.ServerCtx) gin.HandlerFunc {
	return func(c *gin.Context) {
		total, err := service.SyncNftsFromCoingecko(c.Request.Context(), svcCtx)
		if err != nil {
			xhttp.Error(c, errcode.NewCustomErr(err.Error()))
			return
		}
		xhttp.OkJson(c, fmt.Sprintf("sync nfts from coingecko success, total=%d, please wait for a while to see the updated data.", total))
	}
}

// GetNftDataHandler 查询单个NFT data
func GetNftDataHandler(svcCtx *svc.ServerCtx) gin.HandlerFunc {
	return func(c *gin.Context) {
		nftId := c.Param("nftId")
		if nftId == "" {
			xhttp.Error(c, errcode.NewCustomErr("nftId param is nil."))
			return
		}
		nftData, err := service.GetNftData(c.Request.Context(), svcCtx, nftId)
		if err != nil {
			xhttp.Error(c, errcode.NewCustomErr(err.Error()))
			return
		}
		xhttp.OkJson(c, nftData)
	}
}

// 查询nfts
func SearchNftsHandler(svcCtx *svc.ServerCtx) gin.HandlerFunc {
	return func(c *gin.Context) {
		query := c.Query("query")
		if query == "" {
			xhttp.Error(c, errcode.NewCustomErr("Query param is nil."))
			return
		}

		fmt.Printf("Received query: %s\n", query)
		res, err := service.SearchNfts(c.Request.Context(), svcCtx, query)
		if err != nil {
			xhttp.Error(c, errcode.NewCustomErr(err.Error()))
			return
		}
		xhttp.OkJson(c, res)
	}
}
