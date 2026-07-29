package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Body struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func OK(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Body{Code: 0, Message: "ok", Data: data})
}

func Created(c *gin.Context, data interface{}) {
	c.JSON(http.StatusCreated, Body{Code: 0, Message: "created", Data: data})
}

func Fail(c *gin.Context, status, code int, msg string) {
	c.JSON(status, Body{Code: code, Message: msg})
}

func FailWithData(c *gin.Context, status, code int, msg string, data interface{}) {
	c.JSON(status, Body{Code: code, Message: msg, Data: data})
}
