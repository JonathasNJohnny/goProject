package routes

import (
	userController "github.com/JonathasNJohnny/goProject/src/controller/userController"

	"github.com/gin-gonic/gin"
)

func InitRoutes(r *gin.RouterGroup) {
	r.GET("/getUserById/:id", userController.GetUserByID)
	r.GET("/getUserByEmail/:email", userController.GetUserByEmail)
	r.POST("/createUser", userController.CreateUser)
	r.PUT("/updateUser/:id", userController.UpdateUser)
	r.DELETE("/deleteUser/:id", userController.DeleteUser)
}