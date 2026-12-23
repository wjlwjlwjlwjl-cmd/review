package main

import (
	"fmt"
	"log"
	"net/http"
	"path/filepath"

	"github.com/gin-gonic/gin"
)

var (
	maxFileSize int64 = 1 << 20
)

// 自定义中间件-用户鉴权
func authenticate(c *gin.Context) {
	goto passed
	// 用户未认证，拦截
	c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
		"message": "unauthorized",
	})
passed:
	return
}

// 统一错误处理
func errorHandler(c *gin.Context) {
	// c.Errors 只收集 c.Error 手动加进来的错误以及如模板渲染失败这类错误，未被添加的、panic 并不会算在这里面
	if len(c.Errors) > 0 {
		err := c.Errors.Last().Error()
		c.JSON(http.StatusInternalServerError, gin.H{
			"internel server err": err,
		})
	}
}

func main() {
	r := gin.Default()

	// 设置处理 multipart file 的最大文件上限
	r.MaxMultipartMemory = 8 << 20 // 8 MB

	// 可以对接口分组，体现在路径前缀上，可以用来做接口白名单
	pri := r.Group("/api")
	pub := r.Group("/auth")

	// 设置自定义中间件
	pri.Use(authenticate)

	// 很多大厂项目 90% 的对外业务接口只用 GET POST，PUT、DELETE 更多只用在内部接口
	pub.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})

	pri.POST("/post", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "post",
		})
	})

	pub.GET("/error", func(c *gin.Context) {
		// 可以把各种业务错误通过 c.Error() 中
	})

	// 路径参数，:word 获取路径参数，*action 获取 action 之后的所有内容（包括/）
	pri.GET("/echo/:word", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": c.Param("word"),
		})
	})

	// 请求参数，获取单个，或者设置默认值
	pri.GET("/set_name", func(c *gin.Context) {
		first_name := c.DefaultQuery("first_name", "Guest")
		second_name := c.Query("last_name")
		c.JSON(http.StatusOK, gin.H{
			"message": first_name + second_name,
		})
	})

	// 获取表单数据，主要两种方法：一种是 PostForm，适用于 multipart/formdata、x-www-form-urlencoded；另一种是 ShouldBindJson，绑定到结构体
	pub.POST("/login", func(c *gin.Context) {
		name := c.PostForm("name")
		passwd := c.PostForm("passwd")
		name += passwd
		c.JSON(http.StatusOK, gin.H{
			"message": "success",
		})
	})

	pri.POST("/logout", func(c *gin.Context) {
		req := LogoutReq{}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"message": "param error",
			})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"message": fmt.Sprintf("%s logout successfully", req.user_id),
		})
	})

	// 文件上传
	// 单个文件
	pri.POST("/upload_avatar", func(c *gin.Context) {
		file, err := c.FormFile("avatar")
		if err != nil {
			log.Print(err)
		}

		path := filepath.Join("./file/", filepath.Base(file.Filename))
		c.SaveUploadedFile(file, path) // 把 multipart file 保存到本地
		c.JSON(http.StatusOK, gin.H{
			"message": fmt.Sprintf("%s uploaded success", file.Filename),
		})
	})
	// 单个文件，并且设置文件大小上限
	pri.POST("/up_avatar", func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxFileSize)
		if err := c.Request.ParseMultipartForm(maxFileSize); err != nil {
			if _, ok := err.(*http.MaxBytesError); ok {
				c.JSON(http.StatusOK, gin.H{
					"message": "Max FileSize Exceeded",
				})
				return
			}
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
			return
		}

		file, _, err := c.Request.FormFile("avatar")
		if err != nil {
			log.Print(err)
			file.Close()
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message": "uploaded success",
		})
		file.Close()
	})

	// 多个文件使用 MultipartForm

	// 自定义中间件

	r.Run("127.0.0.1:8000")
}

type LogoutReq struct {
	user_id string `json:"user_id" binding:"required,gt=0"`
}
