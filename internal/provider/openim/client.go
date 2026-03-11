package openim

import (
	// sdk "github.com/openimsdk/openim-sdk-core/v3/open_im_sdk"
	// sdkStruct "github.com/openimsdk/openim-sdk-core/v3/sdk_struct"
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	pbConstant "github.com/openimsdk/protocol/constant"

	"github.com/go-redis/redis/v8"
	"github.com/ranxx/go-server-template/config"
	"github.com/ranxx/go-server-template/internal/constants"
	"github.com/ranxx/go-server-template/internal/db"
	"github.com/ranxx/go-server-template/internal/errors"
	"github.com/ranxx/go-server-template/pkg/grequests"
	"github.com/ranxx/go-server-template/pkg/log"
)

// Init init
func Init(config config.OpenIM) {
	// sdkConfig := sdkStruct.IMConfig{
	// 	PlatformID: pbConstant.AdminPlatformID,
	// 	ApiAddr:    config.APIAddr,
	// 	WsAddr:     config.WebsocketIP,
	// }
	// sdk.InitSDK(NewDefaultOnConnListener(), config.AppID, sdkConfig)

	NewClient(config)
}

var _client *Client

// Client client
type Client struct {
	*config.OpenIM
}

// NewClient new client
func NewClient(config config.OpenIM) *Client {
	if _client != nil {
		return _client
	}
	_client = &Client{
		OpenIM: &config,
	}
	return _client
}

// GetClient get client
func GetClient() *Client {
	return _client
}

func (c *Client) getToken(ctx context.Context) (string, error) {
	token, err := db.Redis().Get(ctx, constants.RedisKeyOpenIMToken).Result()
	if err == nil {
		return token, nil
	}
	if err != nil && !errors.Is(err, redis.Nil) {
		log.Logrus().Errorln(err)
		return "", err
	}

	header := http.Header{}
	header.Set("operationID", fmt.Sprintf("%v", time.Now().Unix()))

	req := map[string]interface{}{
		"secret": c.AppID,
		"userID": c.UserID,
	}

	resp := struct {
		Response
		Data TokenResponse `json:"data"`
	}{}

	err = grequests.Post(ctx, c.APIAddr+"/auth/get_admin_token", header, req, &resp)
	if err != nil {
		log.Logrus().Errorln(err)
		return "", err
	}
	db.Redis().Set(ctx, constants.RedisKeyOpenIMToken, resp.Data.Token, time.Duration(resp.Data.ExpireTimeSeconds-60)*time.Second)
	return resp.Data.Token, nil
}

func (c *Client) getUserID(userID string) string {
	return strings.ReplaceAll(userID, "-", "")
}

// Register register
func (c *Client) Register(ctx context.Context, userID, userName, avatarURL string) error {
	token, err := c.getToken(ctx)
	if err != nil {
		log.Logrus().Errorln(err)
		return err
	}

	header := make(http.Header)
	header.Set("operationID", fmt.Sprintf("%v", time.Now().UnixNano()))
	header.Set("token", token)

	req := map[string]interface{}{
		"users": []map[string]interface{}{
			{
				"userID":   c.getUserID(userID),
				"nickname": userName,
				"faceURL":  avatarURL,
			},
		},
	}
	resp := Response{}

	if err := grequests.Post(ctx, c.APIAddr+"/user/user_register", header, req, &resp); err != nil {
		log.Logrus().Errorln(err)
		return err
	}

	if resp.ErrCode != 0 {
		log.Logrus().Errorln(resp.ErrMsg, resp.ErrCode)
		return errors.NewErrCode(errors.ErrNumber(resp.ErrCode), resp.ErrMsg)
	}
	return nil
}

// GetUserToken get user token
func (c *Client) GetUserToken(ctx context.Context, userID string) (string, error) {
	token, err := c.getToken(ctx)
	if err != nil {
		log.Logrus().Errorln(err)
		return "", err
	}

	header := make(http.Header)
	header.Set("operationID", fmt.Sprintf("%v", time.Now().UnixNano()))
	header.Set("token", token)

	req := map[string]interface{}{
		"platformID": pbConstant.IOSPlatformID,
		"userID":     c.getUserID(userID),
	}
	resp := struct {
		Response
		Data TokenResponse `json:"data"`
	}{}

	if err := grequests.Post(ctx, c.APIAddr+"/auth/get_user_token", header, &req, &resp); err != nil {
		log.Logrus().Errorln(err)
		return "", err
	}

	if resp.ErrCode != 0 {
		log.Logrus().Errorln(resp.ErrMsg, resp.ErrCode)
		return "", errors.NewErrCode(errors.ErrNumber(resp.ErrCode), resp.ErrMsg)
	}
	return resp.Data.Token, nil
}

// Update upadte
func (c *Client) Update(ctx context.Context, userID, userName, avatarURL string) error {
	token, err := c.getToken(ctx)
	if err != nil {
		log.Logrus().Errorln(err)
		return err
	}

	header := make(http.Header)
	header.Set("operationID", fmt.Sprintf("%v", time.Now().UnixNano()))
	header.Set("token", token)

	req := map[string]interface{}{
		"userInfo": map[string]interface{}{
			"userID":   c.getUserID(userID),
			"nickname": userName,
			"faceURL":  avatarURL,
		},
	}
	resp := Response{}

	if err := grequests.Post(ctx, c.APIAddr+"/user/update_user_info_ex", header, req, &resp); err != nil {
		log.Logrus().Errorln(err)
		return err
	}

	if resp.ErrCode != 0 {
		log.Logrus().Errorln(resp.ErrMsg, resp.ErrCode)
		return errors.NewErrCode(errors.ErrNumber(resp.ErrCode), resp.ErrMsg)
	}
	return nil
}
