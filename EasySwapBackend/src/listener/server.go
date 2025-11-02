package listener

import (
	"context"
	"math"
	"time"

	"github.com/ProjectsTask/EasySwapBackend/src/config"
	"github.com/ProjectsTask/EasySwapBackend/src/service/svc"
	"github.com/ProjectsTask/EasySwapBackend/src/service/v1"
	"github.com/ProjectsTask/EasySwapBase/logger/xzap"
	"github.com/ProjectsTask/EasySwapBase/stores/gdb/orderbookmodel/base"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/threading"
	"go.uber.org/zap"
)

type Server struct {
	Ctx                            context.Context
	SvcCtx                         *svc.ServerCtx
	NftFloorPriceDiffWarnThreshold float64
}

func New(c *config.Config, ctx context.Context, svcCtx *svc.ServerCtx) *Server {
	return &Server{
		Ctx:                            ctx,
		SvcCtx:                         svcCtx,
		NftFloorPriceDiffWarnThreshold: c.NftFloorPriceDiffWarnThreshold,
	}
}

func (s *Server) Start() {
	threading.GoSafe(s.ListenNftFloorPriceAndWraning)
}

func (s *Server) Stop() {

}

func (s *Server) ListenNftFloorPriceAndWraning() {
	if s.NftFloorPriceDiffWarnThreshold <= 0 {
		logx.Infof("NftFloorPriceDiffWarnThreshold is not set, skip listening nft floor price warning")
		return
	}

	for {
		var results []base.UserSelectedNft
		if err := s.SvcCtx.DB.WithContext(s.Ctx).Table(base.UserSelectedNftTableName()).
			Find(&results).Error; err != nil {
			xzap.WithContext(s.Ctx).Error("failed to query user selected nfts", zap.Error(err))
			time.Sleep(time.Minute)
			continue
		}

		xzap.WithContext(s.Ctx).Info("start sync user selected nft data", zap.Int("count", len(results)))

		for _, result := range results {
			nftId := result.NftId
			nftData, err := s.SvcCtx.Dao.GetNftData(s.Ctx, nftId)
			if err != nil || nftData.UpdateTime > time.Now().Add(-10 * time.Minute).UnixMilli() {
				// skip if nft is updated within 10 minutes
				xzap.WithContext(s.Ctx).Info("skip sync nft data", zap.String("nftId", nftId))
				continue
			}
			xzap.WithContext(s.Ctx).Info("start sync nft data from coinge cko", zap.String("nftId", nftId))
			newNftData, err := service.SyncNftDataFromCoingecko(s.Ctx, s.SvcCtx, nftId)
			if err != nil {
				xzap.WithContext(s.Ctx).Error("failed to sync nft data", zap.Error(err), zap.String("nftId", nftId))
				time.Sleep(20 * time.Second)
				continue
			}
			// Calculate absolute difference
			priceDiff := math.Abs(nftData.FloorPrice.Usd - newNftData.FloorPrice.Usd)

			if priceDiff > s.NftFloorPriceDiffWarnThreshold {
				xzap.WithContext(s.Ctx).Warn("NFT floor price warning",
					zap.String("nftId", nftId),
					zap.String("name", newNftData.Name),
					zap.Float64("oldPrice(usd)", nftData.FloorPrice.Usd),
					zap.Float64("newPrice(usd)", newNftData.FloorPrice.Usd),
					zap.Float64("priceDiff", priceDiff),
					zap.Float64("threshold", s.NftFloorPriceDiffWarnThreshold))
			} else {
				xzap.WithContext(s.Ctx).Info("NFT floor price",
					zap.String("nftId", nftId),
					zap.String("name", newNftData.Name),
					zap.Float64("oldPrice(usd)", nftData.FloorPrice.Usd),
					zap.Float64("newPrice(usd)", newNftData.FloorPrice.Usd),
				)
			}
			time.Sleep(20 * time.Second)
		}
		time.Sleep(time.Minute)
	}
}
