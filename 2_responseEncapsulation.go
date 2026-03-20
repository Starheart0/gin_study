package main

import (
	"gin_study/res"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	r.GET("/login", func(c *gin.Context) {
		//c.JSON(200, gin.H{"Code": 0, "msg": "AC", "data": gin.H{}})
		res.OkWithMsg(c, "Login AC")
	})
	r.GET("/users", func(c *gin.Context) {
		//c.JSON(200, gin.H{"Code": 0, "msg": "AC", "data": gin.H{}})
		res.OkWithData(c, map[string]any{
			"name": "StarHeart",
		})
	})

	r.POST("/users", func(c *gin.Context) {
		//c.JSON(200, gin.H{"Code": 0, "msg": "AC", "data": gin.H{}})
		res.FailWithMsg(c, "Parameter error")
	})

	r.Run(":8080")
}
