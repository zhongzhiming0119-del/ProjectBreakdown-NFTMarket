package v1

import (
	"github.com/ProjectsTask/EasySwapBase/errcode"
	"github.com/ProjectsTask/EasySwapBase/kit/validator"
	"github.com/ProjectsTask/EasySwapBase/xhttp"
	"github.com/gin-gonic/gin"

	"github.com/ProjectsTask/EasySwapBackend/src/api/middleware"
	"github.com/ProjectsTask/EasySwapBackend/src/service/svc"
	"github.com/ProjectsTask/EasySwapBackend/src/service/v1"
	"github.com/ProjectsTask/EasySwapBackend/src/types/v1"
)

func UserLoginHandler(svcCtx *svc.ServerCtx) gin.HandlerFunc {
	return func(c *gin.Context) {
		req := types.LoginReq{}
		if err := c.BindJSON(&req); err != nil {
			xhttp.Error(c, err)
			return
		}
		// 从请求头中获取Signature
		signature := c.Request.Header.Get("X-Signature")
		req.Signature = signature

		// 参数校验
		if req.Signature == "" {
			xhttp.Error(c, errcode.NewCustomErr("signature is nil"))
		}
		if err := validator.Verify(&req); err != nil {
			xhttp.Error(c, errcode.NewCustomErr(err.Error()))
			return
		}

		res, err := service.UserLogin(c.Request.Context(), svcCtx, req)
		if err != nil {
			xhttp.Error(c, errcode.NewCustomErr(err.Error()))
			return
		}

		xhttp.OkJson(c, types.UserLoginResp{
			Result: res,
		})
	}
}

func GetLoginMessageHandler(svcCtx *svc.ServerCtx) gin.HandlerFunc {
	return func(c *gin.Context) {
		address := c.Params.ByName("address")
		if address == "" {
			xhttp.Error(c, errcode.NewCustomErr("user addr is null"))
			return
		}

		res, err := service.GetUserLoginMsg(c.Request.Context(), svcCtx, address)
		if err != nil {
			xhttp.Error(c, errcode.NewCustomErr(err.Error()))
			return
		}

		xhttp.OkJson(c, res)
	}
}

func GetSigStatusHandler(svcCtx *svc.ServerCtx) gin.HandlerFunc {
	return func(c *gin.Context) {
		userAddr := c.Params.ByName("address")
		if userAddr == "" {
			xhttp.Error(c, errcode.NewCustomErr("user addr is null"))
			return
		}

		res, err := service.GetSigStatusMsg(c.Request.Context(), svcCtx, userAddr)
		if err != nil {
			xhttp.Error(c, errcode.NewCustomErr(err.Error()))
			return
		}

		xhttp.OkJson(c, res)
	}
}

// 添加自选NFT
func AddSelectedNftHandler(svcCtx *svc.ServerCtx) gin.HandlerFunc {
	return func(c *gin.Context) {
		nftId := c.Query("nft_id")
		if nftId == "" {
			xhttp.Error(c, errcode.NewCustomErr("nft id is null"))
			return
		}

		addrs, err := middleware.GetAuthUserAddress(c, svcCtx.KvStore)
		if err != nil {
			xhttp.Error(c, errcode.NewCustomErr("failed on get user address"))
			return
		}

		if err := service.AddSelectedNft(c.Request.Context(), svcCtx, addrs[0], nftId); err != nil {
			xhttp.Error(c, errcode.NewCustomErr(err.Error()))
			return
		}

		xhttp.OkJson(c, nil)
	}
}

// 删除自选NFT
func DelSelectedNftHandler(svcCtx *svc.ServerCtx) gin.HandlerFunc {
	return func(c *gin.Context) {
		nftId := c.Query("nft_id")
		if nftId == "" {
			xhttp.Error(c, errcode.NewCustomErr("nft id is null"))
			return
		}

		addrs, err := middleware.GetAuthUserAddress(c, svcCtx.KvStore)
		if err != nil {
			xhttp.Error(c, errcode.NewCustomErr("failed on get user address"))
			return
		}

		if err := service.DelSelectedNft(c.Request.Context(), svcCtx, addrs[0], nftId); err != nil {
			xhttp.Error(c, errcode.NewCustomErr(err.Error()))
			return
		}

		xhttp.OkJson(c, nil)
	}
}
// 自选NFT列表
func ListSelectedNftHandler(svcCtx *svc.ServerCtx) gin.HandlerFunc {
	return func(c *gin.Context) {

		addrs, err := middleware.GetAuthUserAddress(c, svcCtx.KvStore)
		if err != nil {
			xhttp.Error(c, errcode.NewCustomErr("failed on get user address"))
			return
		}

		res, err := service.ListSelectedNft(c.Request.Context(), svcCtx, addrs[0])
		if err != nil {
			xhttp.Error(c, errcode.NewCustomErr(err.Error()))
			return
		}

		xhttp.OkJson(c, res)

	}
}
