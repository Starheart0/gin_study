package main

import (
	"fmt"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()
	r.GET("/users", func(c *gin.Context) {
		form, err := c.MultipartForm()
		if err != nil {
			fmt.Println(err)
			return
		}
		for _, headers := range form.File {
			for _, header := range headers {
				c.SaveUploadedFile(header, "uploads/xxx/yyy/"+header.Filename)
			}
		}
	})
	r.Run(":8080")
}
