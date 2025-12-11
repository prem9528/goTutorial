package controllers

import (
	"github.com/gin-gonic/gin"
	"github.com/yourname/goTutorial/initilizers"
	model "github.com/yourname/goTutorial/models"
)

func Postcreate(c *gin.Context) {
	// get data from req body
	var body struct {
		Title string
		Body  string
	}
	c.Bind(&body)

	// create a post
	post := model.Post{Title: body.Title, Body: body.Body}

	result := initilizers.DB.Create(&post)

	if result.Error != nil {
		c.JSON(400, gin.H{
			"error": result.Error.Error(),
		})
		return
	}

	// return it as response
	c.JSON(200, gin.H{
		"post": post,
	})
}

func Getposts(c *gin.Context) {
	// get the data
	var posts []model.Post
	result := initilizers.DB.Find(&posts)

	if result.Error != nil {
		c.JSON(400, gin.H{
			"error": result.Error.Error(),
		})
		return
	}

	// show the data
	c.JSON(200, gin.H{
		"posts": posts,
	})
}

func Postshow(c *gin.Context) {
	// get id from req params
	id := c.Param("id")

	// get the data
	var post model.Post
	result := initilizers.DB.First(&post, id)

	if result.Error != nil {
		c.JSON(400, gin.H{
			"error": result.Error.Error(),
		})
		return
	}

	// show the data
	c.JSON(200, gin.H{
		"post": post,
	})
}

func Postupdate(c *gin.Context) {
	// get id from req params
	id := c.Param("id")
	// get data from req body
	var body struct {
		Title string
		Body  string
	}
	c.Bind(&body)

	// find the post we want to update
	var post model.Post
	initilizers.DB.First(&post, id)

	// update it
	initilizers.DB.Model(&post).Updates(model.Post{Title: body.Title, Body: body.Body})
	// return it as response
	c.JSON(200, gin.H{
		"post": post,
	})
}

func Postdelete(c *gin.Context) {
	// get id from req params
	id := c.Param("id")
	// get the data
	var post model.Post
	result := initilizers.DB.First(&post, id)

	if result.Error != nil {
		c.JSON(400, gin.H{
			"error": result.Error.Error(),
		})
		return
	}
	// delete the post
	initilizers.DB.Delete(&model.Post{}, id)
	// return response
	c.JSON(200, gin.H{
		"message": "post deleted successfully for id:" + id,
	})
}
