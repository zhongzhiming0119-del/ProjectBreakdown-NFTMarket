package service

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/ProjectsTask/EasySwapBase/errcode"
	"github.com/ProjectsTask/EasySwapBase/stores/gdb/orderbookmodel/base"
	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/google/uuid"
	"github.com/pkg/errors"

	"github.com/ProjectsTask/EasySwapBackend/src/api/middleware"
	"github.com/ProjectsTask/EasySwapBackend/src/service/svc"
	"github.com/ProjectsTask/EasySwapBackend/src/types/v1"
)

func getUserLoginMsgCacheKey(address string) string {
	return middleware.CR_LOGIN_MSG_KEY + ":" + strings.ToLower(address)
}

func getUserLoginTokenCacheKey(address string) string {
	return middleware.CR_LOGIN_KEY + ":" + strings.ToLower(address)
}

func UserLogin(ctx context.Context, svcCtx *svc.ServerCtx, req types.LoginReq) (*types.UserLoginInfo, error) {
	// 返回结果
	res := types.UserLoginInfo{}

	//todo: add verify signature
	ok := verifySignature(req.Message, req.Signature, req.Address)
	if !ok {
		return nil, errors.New("invalid signature")
	}

	// 从缓存中获取登录消息UUID
	cachedUUID, err := svcCtx.KvStore.Get(getUserLoginMsgCacheKey(req.Address))
	if cachedUUID == "" || err != nil {
		return nil, errcode.ErrTokenExpire
	}

	// 分割消息获取UUID
	splits := strings.Split(req.Message, "Nonce:")
	if len(splits) != 2 {
		return nil, errcode.ErrTokenExpire
	}

	// 获取登录UUID并验证
	loginUUID := strings.Trim(splits[1], "\n")
	if loginUUID != cachedUUID {
		return nil, errcode.ErrTokenExpire
	}

	// 查询用户信息
	user, err := svcCtx.Dao.GetUserByAddress(ctx, req.Address)
	if err != nil {
		return nil, errors.Wrap(err, "failed on get user info")
	}

	// 如果用户不存在则创建新用户
	if user.Id == 0 {
		now := time.Now().UnixMilli()
		user := &base.User{
			Address:    req.Address,
			IsAllowed:  false,
			IsSigned:   true,
			CreateTime: now,
			UpdateTime: now,
		}
		if err := svcCtx.DB.WithContext(ctx).Table(base.UserTableName()).Create(user).Error; err != nil {
			return nil, errors.Wrap(err, "failed on create new user")
		}
	}

	// 生成用户token
	tokenKey := getUserLoginTokenCacheKey(req.Address)
	userToken, err := AesEncryptOFB([]byte(tokenKey), []byte(middleware.CR_LOGIN_SALT))
	if err != nil {
		return nil, errors.Wrap(err, "failed on get user token")
	}

	// 缓存用户token
	if err := CacheUserToken(svcCtx, tokenKey, strconv.FormatInt(user.Id, 10)); err != nil {
		return nil, err
	}

	// 设置返回结果
	res.Token = hex.EncodeToString(userToken)
	res.IsAllowed = user.IsAllowed

	return &res, err
}

func verifySignature(message, signature, address string) bool {
	// 获取消息的哈希值
	msgHash := accounts.TextHash([]byte(message))

	// 解码签名
	sig, err := hexutil.Decode(signature)
	if err != nil {
		fmt.Printf("failed to decode signature: %v", err.Error())
		return false
	}
	if len(sig) != 65 {
		fmt.Printf("invalid Ethereum signature length: %v", len(sig))
		return false
	}
	if sig[64] != 27 && sig[64] != 28 {
		fmt.Printf("invalid Ethereum signature (V is not 27 or 28): %v", sig[64])
		return false
	}

	// 获取签名的公钥
	// recover public key from signature and verify it matches the from address
	sig[crypto.RecoveryIDOffset] -= 27 // Transform yellow paper V from 27/28 to 0/1
	recoveredPubilckey, err := crypto.SigToPub(msgHash, sig)
	if err != nil {
		fmt.Printf("failed to recover public key: %v", err.Error())
		return false
	}
	recoveredAddr := crypto.PubkeyToAddress(*recoveredPubilckey)
	// 验证签名
	if strings.EqualFold(address, recoveredAddr.Hex()) {
		return true
	}
	fmt.Printf("invalid signature for address: %s", address)
	return false
}

// 把token写入redis
func CacheUserToken(svcCtx *svc.ServerCtx, tokenKey, token string) error {
	if err := svcCtx.KvStore.Setex(tokenKey, token, 30*24*60*60); err != nil {
		return err
	}

	return nil
}

func AesEncryptOFB(data []byte, key []byte) ([]byte, error) {
	data = PKCS7Padding(data, aes.BlockSize)
	block, _ := aes.NewCipher([]byte(key))
	out := make([]byte, aes.BlockSize+len(data))
	iv := out[:aes.BlockSize]
	if _, err := io.ReadFull(rand.Reader, iv); err != nil {
		return nil, err
	}

	stream := cipher.NewOFB(block, iv)
	stream.XORKeyStream(out[aes.BlockSize:], data)
	return out, nil
}

// 补码
// AES加密数据块分组长度必须为128bit(byte[16])，密钥长度可以是128bit(byte[16])、192bit(byte[24])、256bit(byte[32])中的任意一个。
func PKCS7Padding(ciphertext []byte, blocksize int) []byte {
	padding := blocksize - len(ciphertext)%blocksize
	padtext := bytes.Repeat([]byte{byte(padding)}, padding)
	return append(ciphertext, padtext...)
}

func genLoginTemplate(nonce string) string {
	return fmt.Sprintf("Welcome to EasySwap!\nNonce:%s", nonce)
}

func GetUserLoginMsg(ctx context.Context, svcCtx *svc.ServerCtx, address string) (*types.UserLoginMsgResp, error) {
	uuid := uuid.NewString()
	loginMsg := genLoginTemplate(uuid)
	if err := svcCtx.KvStore.Setex(getUserLoginMsgCacheKey(address), uuid, 72*60*60); err != nil {
		return nil, errors.Wrap(err, "failed on generate login msg")
	}

	return &types.UserLoginMsgResp{Address: address, Message: loginMsg}, nil
}

func GetSigStatusMsg(ctx context.Context, svcCtx *svc.ServerCtx, userAddr string) (*types.UserSignStatusResp, error) {
	isSigned, err := svcCtx.Dao.GetUserSigStatus(ctx, userAddr)
	if err != nil {
		return nil, errors.Wrap(err, "failed on get user sign status")
	}

	return &types.UserSignStatusResp{IsSigned: isSigned}, nil
}

// 添加自选NFT
func AddSelectedNft(ctx context.Context, svcCtx *svc.ServerCtx, address string, nftId string) error {
	// 查询用户信息
	user, err := svcCtx.Dao.GetUserByAddress(ctx, address)
	if err != nil || user.Id == 0 {
		return errors.Wrap(err, "failed on get user info")
	}

	return svcCtx.Dao.AddSelectedNfts(ctx, user.Id, nftId)
}

// 删除自选NFT
func DelSelectedNft(ctx context.Context, svcCtx *svc.ServerCtx, address string, nftId string) error {
	// 查询用户信息
	user, err := svcCtx.Dao.GetUserByAddress(ctx, address)
	if err != nil || user.Id == 0 {
		return errors.Wrap(err, "failed on get user info")
	}

	return svcCtx.Dao.DelSelectedNfts(ctx, user.Id, nftId)
}

// 自选NFT列表
func ListSelectedNft(ctx context.Context, svcCtx *svc.ServerCtx, address string) ([]types.ListUserSelectedNftResp, error) {

	// 查询用户信息
	user, err := svcCtx.Dao.GetUserByAddress(ctx, address)
	if err != nil || user.Id == 0 {
		return nil, errors.Wrap(err, "failed on get user info")
	}

	var results []types.ListUserSelectedNftResp

	if err := svcCtx.DB.WithContext(ctx).Table(base.NftTableName()).
		Select("ob_nfts.*").
		Joins("JOIN  ob_user_selected_nfts on  ob_user_selected_nfts.nft_id = ob_nfts.id").
		Where("ob_user_selected_nfts.user_id = ?", user.Id).
		Find(&results).Error; err != nil {
		return nil, errors.Wrap(err, "failed on get user selected nfts")
	}

	return results, nil
}
