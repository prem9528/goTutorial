package main

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/yourname/goTutorial/controllers"
	"github.com/yourname/goTutorial/initilizers"
)

func init() {
	initilizers.Loadenv()
	initilizers.ConnectDB()
}
func main() {
	fmt.Println("starting the application...")
	router := gin.Default()
	router.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "everthing is working fine",
		})
	})
	router.POST("/post", controllers.Postcreate)
	router.PUT("/posts/:id", controllers.Postupdate)
	router.GET("/posts", controllers.Getposts)
	router.GET("/post/:id", controllers.Postshow)
	
	router.DELETE("/post/:id", controllers.Postdelete)
	router.Run() // listens on 0.0.0.0:8080 by default
}
