package v1

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

type Response struct {
	Error error       `json:"error,omitempty"`
	Data  interface{} `json:"data,omitempty"`
}

func HandleSuccess(ctx *gin.Context, data interface{}) {
	if data == nil {
		data = map[string]interface{}{}
	}
	resp := Response{Data: data}
	ctx.JSON(http.StatusOK, resp)
}

func HandleError(ctx *gin.Context, httpCode int, err error, data interface{}) {
	if data == nil {
		data = map[string]string{}
	}
	resp := Response{Error: err, Data: data}
	ctx.JSON(httpCode, resp)
}

type Error struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

var errorCodeMap = map[*Error]int{}

func newError(code int, msg string) error {
	err := &Error{Code: code, Message: msg}
	errorCodeMap[err] = code
	return err
}

func (e Error) Error() string {
	return e.Message
}
