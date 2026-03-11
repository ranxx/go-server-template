package middleware

import (
	"net/http"

	xContext "context"

	"github.com/gin-gonic/gin"
	"github.com/ranxx/go-server-template/internal/auth"
	"github.com/ranxx/go-server-template/internal/constants"
	"github.com/ranxx/go-server-template/internal/dao"
	"github.com/ranxx/go-server-template/internal/errors"
	"github.com/ranxx/go-server-template/internal/models"
	"github.com/ranxx/go-server-template/pkg/context"
	"github.com/ranxx/go-server-template/pkg/log"
)

func jwtGinAuth(ctx *gin.Context) error {
	token := ctx.Request.Header.Get(constants.DefaultHeaderAuthorization)
	if token == "null" || token == "" {
		return errors.NewErrCode(errors.ErrTokenInvalid, "The request is not carried token, no permission to access")
	}
	data, err := auth.VerifyJWT(token)
	if err != nil {
		return errors.NewErrCode(errors.ErrTokenInvalid, "Token verification failed")
	}
	item, err := dao.GetUser().Get(ctx, data.ID)
	if err != nil && !errors.IsCode(err, errors.ErrUserNotFound) {
		log.Logrus().WithField("userid", data.ID).WithField("token", token).Errorf("查询user失败 err:%s", err)
		return errors.NewErrCode(errors.ErrBadRequest, err.Error())
	}
	if err != nil {
		log.Logrus().WithField("userid", data.ID).WithField("token", token).Errorf("user不存在 err:%s", err)
		return errors.NewErrCode(errors.ErrUserNotFound, "User not found")
	}
	ctx.Set("user.id", item.GetID())
	ctx.Set("user.item", item)
	return err
}

func jwtAuth(ctx context.Context, w http.ResponseWriter, r *http.Request) error {
	token := r.Header.Get(constants.DefaultHeaderAuthorization)
	if token == "null" || token == "" {
		return errors.NewErrCode(errors.ErrTokenInvalid, "The request is not carried token, no permission to access")
	}
	data, err := auth.VerifyJWT(token)
	if err != nil {
		return errors.NewErrCode(errors.ErrTokenInvalid, "Token verification failed")
	}
	item, err := dao.GetUser().Get(r.Context(), data.ID)
	if err != nil && !errors.IsCode(err, errors.ErrUserNotFound) {
		log.Logrus().WithField("userid", data.ID).WithField("token", token).Errorf("查询user失败 err:%s", err)
		return errors.NewErrCode(errors.ErrBadRequest, err.Error())
	}
	if err != nil {
		log.Logrus().WithField("userid", data.ID).WithField("token", token).Errorf("user不存在 err:%s", err)
		return errors.NewErrCode(errors.ErrUserNotFound, "User not found")
	}
	ctx = WithValue(ctx, "user.id", item.GetID())
	ctx = WithValue(ctx, "user.item", item)
	return err
}

// JwtGinAuth jwt
func JwtGinAuth() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		err := jwtGinAuth(ctx)
		if err != nil {
			ctx.JSON(http.StatusOK, errors.Convert2Response(err))
			ctx.Abort()
			return
		}
		user, err := GetUserItemFromCtx(ctx)
		if err != nil {
			ctx.JSON(http.StatusOK, errors.Convert2Response(err))
			ctx.Abort()
			return
		}
		_ = user
		ctx.Next()
	}
}

// AdminJwtGinAuth jwt
func AdminJwtGinAuth() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		err := jwtGinAuth(ctx)
		if err != nil {
			ctx.JSON(http.StatusOK, errors.Convert2Response(err))
			ctx.Abort()
			return
		}
		user, err := GetUserItemFromCtx(ctx)
		if err != nil {
			ctx.JSON(http.StatusOK, errors.Convert2Response(err))
			ctx.Abort()
			return
		}
		if !user.IsAdmin() {
			err = errors.NewErrCode(errors.ErrUserPermissionDenied, "user has no admin permission")
			ctx.JSON(http.StatusOK, errors.Convert2Response(err))
			ctx.Abort()
			return
		}
		ctx.Next()
	}
}

type httpctx struct {
	context.Context
	mm map[any]any
}

// WithValue returns a copy of parent in which the value associated with key is val.
func WithValue(ctx context.Context, key, val any) context.Context {
	if h, ok := ctx.(*httpctx); ok {
		if h.mm == nil {
			h.mm = make(map[any]any)
		}
		h.mm[key] = val
		return h
	}
	return &httpctx{
		Context: ctx,
		mm:      map[any]any{key: val},
	}
}

func (h *httpctx) Value(key any) any {
	if h.mm == nil {
		return nil
	}
	return h.mm[key]
}

// JwtAuth jwt
func JwtAuth(rw http.ResponseWriter, r *http.Request) (*http.Request, error) {
	ctx := &httpctx{
		Context: xContext.Background(),
		mm:      make(map[any]any),
	}
	r = r.WithContext(ctx)
	err := jwtAuth(ctx, rw, r)
	if err != nil {
		return r, err
	}
	return r, nil
}

// JwtAuth2 jwt
func JwtAuth2(token string) (xContext.Context, error) {
	ctx := &httpctx{
		Context: xContext.Background(),
		mm:      make(map[any]any),
	}
	err := jwtAuth2(ctx, token)
	if err != nil {
		return nil, err
	}
	return ctx, nil
}

// // JwtGinAuthIsAdmin jwt
// func JwtGinAuthIsAdmin() gin.HandlerFunc {
// 	return func(ctx *gin.Context) {
// 		user, err := GetUserItemFromCtx(ctx)
// 		if err != nil {
// 			ctx.JSON(http.StatusOK, errors.Convert2Response(err))
// 			ctx.Abort()
// 			return
// 		}
// 		if !IsAdminUserTokenFromCtx1(ctx) || (user.Type != constants.UserTypeAdmin && user.Type != constants.UserTypeSuper) {
// 			err = errors.NewErrCode(errors.ErrUserPermissionDenied, "账号暂无权限")
// 			ctx.JSON(http.StatusOK, errors.Convert2Response(err))
// 			ctx.Abort()
// 			return
// 		}
// 		ctx.Next()
// 	}
// }

// GetUserIDFromCtx 从ctx拿取 user_id
func GetUserIDFromCtx(ctx context.Context) (string, error) {
	userid := ctx.Value("user.id")
	if userid == nil {
		return "", errors.NewCode(errors.ErrTokenInvalid)
	}
	id, ok := userid.(string)
	if !ok {
		return "", errors.NewCode(errors.ErrTokenInvalid)
	}
	return id, nil
}

// GetUserItemFromCtx 从ctx拿取 user_id
func GetUserItemFromCtx(ctx context.Context) (*models.User, error) {
	userid := ctx.Value("user.item")
	if userid == nil {
		return nil, errors.NewCode(errors.ErrTokenInvalid)
	}
	id, ok := userid.(*models.User)
	if !ok {
		return nil, errors.NewCode(errors.ErrTokenInvalid)
	}
	return id, nil
}

// GetUserItemFromCtx1 从ctx拿取 user_id
func GetUserItemFromCtx1(ctx context.Context) *models.User {
	userid := ctx.Value("user.item")
	if userid == nil {
		return nil
	}
	id, ok := userid.(*models.User)
	if !ok {
		return nil
	}
	return id
}

// WithContext 设置 user 到 context
func WithContext(ctx xContext.Context, user *models.User) context.Context {
	h := &httpctx{
		Context: ctx,
		mm:      make(map[any]any),
	}
	h.mm["user.id"] = user.GetID()
	h.mm["user.item"] = user
	return h
}

// // GenerateToken token
// func GenerateToken(user models.User, admin bool) (string, error) {
// 	tokenM := tokenMap{
// 		ID:    user.ID,
// 		Admin: admin,
// 		Vaild: utils.Passwd(user.Passwd),
// 		Exp:   time.Now().Add(time.Second * time.Duration(config.GetConf().Jwt.Expired)).Unix(),
// 	}
// 	data, err := json.Marshal(tokenM)
// 	if err != nil {
// 		return "", err
// 	}
// 	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
// 		"id":    strconv.FormatInt(user.ID, 10),
// 		"admin": admin,
// 		"exp":   tokenM.Exp, // 可以添加过期时间
// 		"data":  string(data),
// 	})
// 	tokenString, err := token.SignedString([]byte(config.GetConf().Jwt.Token))
// 	// Bearer
// 	return fmt.Sprintf("Bearer %s", tokenString), err
// }

// // ParseToken token
// func ParseToken(tokenString string) (map[string]interface{}, error) {
// 	// Bearer
// 	tokenString = strings.TrimPrefix(tokenString, "Bearer ")
// 	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
// 		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
// 			return nil, fmt.Errorf("Unexpected signing method: %v", token.Header["alg"])
// 		}
// 		return []byte(config.GetConf().Jwt.Token), nil
// 	})
// 	if err != nil {
// 		return nil, err
// 	}
// 	if token == nil || token.Claims == nil {
// 		return nil, fmt.Errorf("parse token failed")
// 	}
// 	claims, ok := token.Claims.(jwt.MapClaims)
// 	if ok && token.Valid {
// 		return claims, nil
// 	}
// 	return claims, err
// }

func jwtAuth2(ctx context.Context, token string) error {
	if token == "null" || token == "" {
		return errors.NewErrCode(errors.ErrTokenInvalid, "The request is not carried token, no permission to access")
	}
	data, err := auth.VerifyJWT(token)
	if err != nil {
		return errors.NewErrCode(errors.ErrTokenInvalid, "Token verification failed")
	}
	item, err := dao.GetUser().Get(ctx, data.ID)
	if err != nil && !errors.IsCode(err, errors.ErrUserNotFound) {
		log.Logrus().WithField("userid", data.ID).WithField("token", token).Errorf("查询user失败 err:%s", err)
		return errors.NewErrCode(errors.ErrBadRequest, err.Error())
	}
	if err != nil {
		log.Logrus().WithField("userid", data.ID).WithField("token", token).Errorf("user不存在 err:%s", err)
		return errors.NewErrCode(errors.ErrUserNotFound, "User not found")
	}
	ctx = WithValue(ctx, "user.id", item.GetID())
	ctx = WithValue(ctx, "user.item", item)
	return err
}
