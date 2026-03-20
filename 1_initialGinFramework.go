package main

import "github.com/gin-gonic/gin"

type Response struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data any    `json:"data"`
}

func Index(c *gin.Context) {
	c.JSON(200, Response{
		Code: 0,
		Msg:  "AC",
		Data: map[string]any{},
	})
}
func main() {
	// initialize
	gin.SetMode("release")
	r := gin.Default()
	// route
	r.GET("/index", Index)
	// run
	r.Run(":8080")
}
