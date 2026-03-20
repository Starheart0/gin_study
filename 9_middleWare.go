package main

import (
	"fmt"

	"github.com/gin-gonic/gin"
)

func M1(c *gin.Context) {
	fmt.Println("M1 in")
	c.Next()
	fmt.Println("M1 out")
}

func M2(c *gin.Context) {
	fmt.Println("M2 in")
	//c.Next()
	c.Abort()
	fmt.Println("M2 out")
}

func GM1(c *gin.Context) {
	fmt.Println("GM1 in")
	c.Set("GM1", "GM1")
	c.Next()
	fmt.Println("GM1 out")
}

func GM2(c *gin.Context) {
	fmt.Println("GM2 in")
	c.Set("GM2", "GM2")
	c.Next()
	fmt.Println("GM2 out")
}

func AuthMiddleware(c *gin.Context) {

}

func Home(c *gin.Context) {
	fmt.Println("Home")
	fmt.Println(c.Get("GM1"))
	fmt.Println(c.Get("GM2"))
	c.String(200, "Home")
}
func main() {
	r := gin.Default()
	g := r.Group("api")
	g.Use(GM1)
	g.Use(GM2)
	g.GET("users", Home)
	r.Run()
}
