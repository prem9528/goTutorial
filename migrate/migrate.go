package main

import (
	"github.com/yourname/goTutorial/initilizers"
	model "github.com/yourname/goTutorial/models"
)

func init() {
	initilizers.Loadenv()
	initilizers.ConnectDB()
}

func main() {
	initilizers.DB.AutoMigrate(&model.Post{})
}
