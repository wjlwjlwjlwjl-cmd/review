package main

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	// 很多大厂项目 90% 的对外业务接口只用 GET POST，PUT、DELETE 更多只用在内部接口
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})

	r.POST("/post", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "post",
		})
	})

	// 路径参数，:word 获取路径参数，*action 获取 action 之后的所有内容（包括/）
	r.GET("/echo/:word", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": c.Param("word"),
		})
	})

	// 请求参数，获取单个，或者设置默认值
	r.GET("/set_name", func(c *gin.Context) {
		first_name := c.DefaultQuery("first_name", "Guest")
		second_name := c.Query("last_name")
		c.JSON(http.StatusOK, gin.H{
			"message": first_name + second_name,
		})
	})

	// 获取表单数据，主要两种方法：一种是 PostForm，适用于 multipart/formdata、x-www-form-urlencoded；另一种是 ShouldBindJson，绑定到结构体
	r.POST("/login", func(c *gin.Context) {
		name := c.PostForm("name")
		passwd := c.PostForm("passwd")
		name += passwd
		c.JSON(http.StatusOK, gin.H{
			"message": "success",
		})
	})

	r.POST("/logout", func(c *gin.Context) {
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

	r.Run("127.0.0.1:8000")
}

type LogoutReq struct {
	user_id string `json:"user_id" binding:"required,gt=0"`
}
