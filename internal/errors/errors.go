package errors

import (
	"errors"
	"fmt"
	"net/http"
)

// ErrNumber ...
type ErrNumber int

// var errors
var (
	Err       ErrNumber = 10000
	CodeMsg   = make(map[ErrNumber]string)
	CodeMsgEn = make(map[ErrNumber]string)
)

// Response ...
type Response struct {
	Code       int         `json:"code"`
	Msg        string      `json:"message"`
	Data       interface{} `json:"data"`
	HTTPStatus int         `json:"-"`
}

// ErrCode ...
type ErrCode struct {
	Code       ErrNumber `json:"code"`
	Msg        string    `json:"message"`
	HTTPStatus int       `json:"-"`
}

func (e ErrCode) Error() string {
	return fmt.Sprintf("code:%d message:%s", e.Code, e.Msg)
}

// Convert2Response ...
func Convert2Response(e error) Response {
	resp := Response{Data: nil}
	switch err := e.(type) {
	case ErrCode:
		resp.Code = int(err.Code)
		resp.Msg = err.Msg
		resp.HTTPStatus = err.HTTPStatus
	case *ErrCode:
		resp.Code = int(err.Code)
		resp.Msg = err.Msg
		resp.HTTPStatus = err.HTTPStatus
	default:
		resp.Code = int(Err)
		resp.Msg = err.Error()
		resp.HTTPStatus = 200
	}
	return resp
}

// IsCode ...
func IsCode(err error, codes ...ErrNumber) bool {
	switch err.(type) {
	case ErrCode:
		ecode := err.(ErrCode)
		for _, v := range codes {
			if v == ecode.Code {
				return true
			}
		}
	case *ErrCode:
		ecode := err.(*ErrCode)
		for _, v := range codes {
			if v == ecode.Code {
				return true
			}
		}
	}
	return false
}

// NewHTTPErr ...
// status default 200
func NewHTTPErr(code ErrNumber, msg string, status ...int) *ErrCode {
	st := 200
	if len(status) > 0 {
		st = status[0]
	}
	return &ErrCode{
		Code:       code,
		Msg:        msg,
		HTTPStatus: st,
	}
}

// NewHTTPBadRequest 400
func NewHTTPBadRequest(msg ...string) *ErrCode {
	str := "请求参数解析失败"
	if len(msg) > 0 {
		str = msg[0]
	}
	return &ErrCode{
		Code:       http.StatusBadRequest,
		Msg:        str,
		HTTPStatus: http.StatusBadRequest,
	}
}

// NewCode ...
func NewCode(code ErrNumber) *ErrCode {
	return newErrorCode(code, "")
}

// NewErrCode ...
func NewErrCode(code ErrNumber, msg string) *ErrCode {
	return newErrorCode(code, msg)
}

func newErrorCode(code ErrNumber, msg string) *ErrCode {
	return &ErrCode{Code: code, Msg: msg}
}

// As errors.As
func As(err error, target any) bool {
	return errors.As(err, target)
}

// Is errors.Is
func Is(err error, target error) bool {
	return errors.Is(err, target)
}

// Join errors.Join
func Join(errs ...error) error {
	return errors.Join(errs...)
}

// New Msg = text, Code = Err
func New(text string) error {
	return &ErrCode{Code: Err, Msg: text}
}

// Unwrap errors.Unwrap
func Unwrap(err error) error {
	return errors.Unwrap(err)
}
