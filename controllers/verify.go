package controllers

import (
	"crypto/sha1"
	"encoding/hex"
	"net/http"
	"sort"
	"strings"

	"github.com/gin-gonic/gin"
)

// VerifyHandler 验证处理函数
func VerifyHandler(c *gin.Context) {
	signature := c.Query("signature")
	timestamp := c.Query("timestamp")
	nonce := c.Query("nonce")
	echostr := c.Query("echostr")
	token := "zkkkkz"

	list := []string{token, timestamp, nonce}
	sort.Strings(list)
	sha1 := sha1.New()
	sha1.Write([]byte(strings.Join(list, "")))
	sha1Str := hex.EncodeToString(sha1.Sum(nil))
	if sha1Str == signature {
		c.String(http.StatusOK, echostr)
	} else {
		c.String(http.StatusOK, "")
	}
}
