package main

import "github.com/gin-gonic/gin"

func main() {
	r := gin.Default()
	//r.Static("st", "static")
	r.StaticFile("abc", "static/abc.txt")
	r.Run(":8080")
}
