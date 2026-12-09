package middleware

import (
	"bytes"
	"fmt"
	"io"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/kumo-go/kmacore/global"
	"github.com/kumo-go/kmacore/model/audit"
	"github.com/kumo-go/kmacore/model/identity"
)

func ErrorToEmail() gin.HandlerFunc {
	return func(c *gin.Context) {
		var username string
		claims, _ := identity.GetClaims(c)
		if claims.Username != "" {
			username = claims.Username
		} else {
			id, _ := strconv.Atoi(c.Request.Header.Get("x-user-id"))
			var u identity.SysUser
			err := global.KMA_DB.Where("id = ?", id).First(&u).Error
			if err != nil {
				username = "Unknown"
			}
			username = u.Username
		}
		fmt.Println(username)
		body, _ := io.ReadAll(c.Request.Body)
		// 再重新写回请求体body中，ioutil.ReadAll会清空c.Request.Body中的数据
		c.Request.Body = io.NopCloser(bytes.NewBuffer(body))
		record := audit.SysOperationRecord{
			Ip:     c.ClientIP(),
			Method: c.Request.Method,
			Path:   c.Request.URL.Path,
			Agent:  c.Request.UserAgent(),
			Body:   string(body),
		}
		now := time.Now()

		c.Next()

		latency := time.Since(now)
		status := c.Writer.Status()
		record.ErrorMessage = c.Errors.ByType(gin.ErrorTypePrivate).String()
		str := "接收到的请求为" + record.Body + "\n" + "请求方式为" + record.Method + "\n" + "报错信息如下" + record.ErrorMessage + "\n" + "耗时" + latency.String() + "\n"
		if status != 200 {
			fmt.Println(str)
			/// TODO
			/// subject := username + "" + record.Ip + "调用了" + record.Path + "报错了"
			/// if err := utils.ErrorToEmail(subject, str); err != nil {
			///	logger.WithCtx(c.Request.Context()).Mod("http").Err(err).Error("ErrorToEmail Failed, err:")
			/// }
		}
	}
}
