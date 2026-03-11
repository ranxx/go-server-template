package middleware

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/ranxx/go-server-template/internal/components"
	"github.com/ranxx/go-server-template/internal/db"
	"github.com/ranxx/go-server-template/internal/errors"
	"github.com/ranxx/go-server-template/internal/version"
	"github.com/ranxx/go-server-template/pkg/context"
	"github.com/ranxx/go-server-template/pkg/log"
	"github.com/ranxx/go-server-template/pkg/utils"
)

// var needTx = map[string]

var skipBody = map[string]map[string]bool{}

// SkipBody skip
func SkipBody(url string, method string) {
	if skipBody[method] == nil {
		skipBody[method] = map[string]bool{}
	}
	skipBody[method][url] = true
}

// EncodeGinResponse ...
type EncodeGinResponse func(ctx *gin.Context) (interface{}, error)

// Gin wrap
func (e EncodeGinResponse) Gin(ctx *gin.Context) {
	resp, err := e(ctx)
	if err != nil {
		components.ServerErrorEncoder(ctx, err, ctx.Writer)
		ctx.Abort()
		return
	}
	components.EncodeHTTPGenericResponse(ctx, ctx.Writer, resp)
}

// GinWithDBTx wrap
func (e EncodeGinResponse) GinWithDBTx(ctx *gin.Context) {
	var (
		resp interface{}
		err  error
	)

	tx := db.GetDefault().Begin()
	defer db.TxCommit(tx, &err)
	ctx = context.GinCtxWithDB(ctx, tx)

	resp, err = e(ctx)
	if err != nil {
		components.ServerErrorEncoder(ctx, err, ctx.Writer)
		ctx.Abort()
		return
	}
	components.EncodeHTTPGenericResponse(ctx, ctx.Writer, resp)
}

// EncodeGinMiddle ...
type EncodeGinMiddle func(ctx *gin.Context) error

// Gin wrap
func (e EncodeGinMiddle) Gin(ctx *gin.Context) {
	err := e(ctx)
	if err == nil {
		return
	}
	components.ServerErrorEncoder(ctx, err, ctx.Writer)
	ctx.Abort()
}

// GinRecover panic
func GinRecover() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				p := utils.CurrentGStack()
				log.Logrus().WithField("kind", "recover").Errorln(p)
				e, ok := err.(error)
				if ok {
					components.ServerErrorEncoder(ctx, e, ctx.Writer)
				} else {
					components.ServerErrorEncoder(ctx, errors.NewErrCode(errors.Err, fmt.Sprintf("%v", err)), ctx.Writer)
				}
				ctx.Abort()
				return
			}
		}()
		ctx.Next()
	}
}

// GinCors 跨域设置
func GinCors() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		method := ctx.Request.Method
		ctx.Header("Access-Control-Allow-Origin", "*")
		// ctx.Header("Access-Control-Allow-Headers", "Content-Type,AccessToken,X-CSRF-Token, Authorization, Token")
		ctx.Header("Access-Control-Allow-Headers", "*")
		// ctx.Header("Access-Control-Allow-Methods", "POST, GET, OPTIONS")
		ctx.Header("Access-Control-Allow-Methods", "*")
		ctx.Header("Access-Control-Allow-Credentials", "true")
		//放行所有OPTIONS方法
		if method == "OPTIONS" {
			ctx.AbortWithStatus(http.StatusNoContent)
		}
		// 处理请求
		ctx.Next()
	}
}

// GinVersion 版本校验中间件
func GinVersion() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		// 获取 header 中的版本和构建号
		ver := ctx.GetHeader("version")
		buildStr := ctx.GetHeader("build")

		// 如果没有版本信息，则跳过检查
		if ver == "" || buildStr == "" {
			log.Logrus().WithFields(map[string]interface{}{
				"version": ver,
				"build":   buildStr,
			}).Warnln("version invalid")
			components.ServerErrorEncoder(ctx, errors.NewCode(errors.ErrVersionInvalid), ctx.Writer)
			ctx.Abort()
			return
		}

		build, err := strconv.ParseInt(buildStr, 10, 64)
		if err != nil {
			ctx.Next()
			return
		}

		// 使用内存数据进行判断：先判断 version 字符串，再判断 build
		needUpdate, isInvalid, err := version.CheckUpdate(ver, build)
		if err != nil {
			ctx.Next()
			return
		}

		if isInvalid {
			log.Logrus().WithFields(map[string]interface{}{
				"version": ver,
				"build":   build,
			}).Warnln("version invalid")
			components.ServerErrorEncoder(ctx, errors.NewCode(errors.ErrVersionInvalid), ctx.Writer)
			ctx.Abort()
			return
		}

		if needUpdate {
			log.Logrus().WithFields(map[string]interface{}{
				"version": ver,
				"build":   build,
			}).Warnln("version need update")
			components.ServerErrorEncoder(ctx, errors.NewCode(errors.ErrVersionUpdate), ctx.Writer)
			ctx.Abort()
			return
		}

		ctx.Next()
	}
}

// GinWriter writer
func GinWriter() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		ctx.Writer = &components.ResponseWriter{ResponseWriter: ctx.Writer}
		ctx.Next()
	}
}

// HTTPLoggerParams http logger params
type HTTPLoggerParams struct {
	URI      string      `json:"uri"`
	Path     string      `json:"path"`
	Method   string      `json:"method"`
	Status   int         `json:"status"`
	ClientIP string      `json:"client_ip"`
	Begin    string      `json:"begin"`
	End      string      `json:"end"`
	Cost     interface{} `json:"cost"`
	BodySize int64       `json:"body_size"`
	Header   http.Header `json:"header"`
	Request  interface{} `json:"request"`
	Response interface{} `json:"response"`
}

// Format format
func (h *HTTPLoggerParams) Format() map[string]interface{} {
	return map[string]interface{}{
		"uri":       h.URI,
		"path":      h.Path,
		"method":    h.Method,
		"status":    h.Status,
		"client_ip": h.ClientIP,
		"begin":     h.Begin,
		"end":       h.End,
		"cost":      h.Cost,
		"body_size": h.BodySize,
		"header":    h.Header,
		"request":   h.Request,
		"response":  h.Response,
	}
}

// GinLogger logger
func GinLogger() gin.HandlerFunc {
	skipf := func(ctx *gin.Context) bool {
		for v := range skipBody[ctx.Request.Method] {
			if strings.HasPrefix(ctx.Request.URL.Path, v) || strings.HasPrefix(v, ctx.Request.URL.Path) ||
				strings.HasSuffix(ctx.Request.URL.Path, v) || strings.HasSuffix(v, ctx.Request.URL.Path) {
				return true
			}
		}
		return false
	}

	return func(ctx *gin.Context) {
		if strings.Contains(ctx.Request.RequestURI, "swagger") {
			ctx.Next()
			return
		}
		writer := &components.ResponseWriter{ResponseWriter: ctx.Writer}
		ctx.Writer = writer

		start := time.Now()
		logg := HTTPLoggerParams{
			URI:      ctx.Request.RequestURI,
			Path:     ctx.Request.URL.Path,
			Method:   ctx.Request.Method,
			ClientIP: ctx.ClientIP(),
			Begin:    utils.TimeNormalFormat(start),
			Header:   ctx.Request.Header,
		}

		skip := skipf(ctx)

		if !skip {
			reBody, err := io.ReadAll(ctx.Request.Body)
			if err != nil {
				ctx.Abort()
				return
			}
			ctx.Request.Body = io.NopCloser(bytes.NewReader(reBody))
			logg.Request = string(reBody)
			if len(reBody) > 2048 {
				logg.Request = fmt.Sprintf("body too long: %d bytes", len(reBody))
			}
		}
		ctx.Next()

		end := time.Now()
		logg.End = utils.TimeNormalFormat(end)
		if !skip {
			logg.Response = writer.Buffer.String()
		}
		logg.Status = writer.Status()
		logg.BodySize = int64(writer.Size())
		logg.Cost = end.Sub(start).String()

		log.Logrus().WithFields(logg.Format()).Infoln("gin log")
	}
}
