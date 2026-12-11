package userController

import (
	"fmt"

	"github.com/JonathasNJohnny/goProject/src/configuration/rest_err"
	userRequest "github.com/JonathasNJohnny/goProject/src/controller/userController/request"
	"github.com/gin-gonic/gin"
)

func CreateUser(c *gin.Context) {
	// Implementation for creating a user
	// err := rest_err.NewBadRequestError("This is a test error message")
	// c.JSON(err.Code, err)

	var userRequest userRequest.UserRequest
	
	if err := c.ShouldBindJSON(&userRequest); err != nil {
		restErr := rest_err.NewBadRequestError(
			fmt.Sprintf("There are some incorrect fields, error = %s", err.Error()),
		)
		c.JSON(restErr.Code, restErr)
		return
	}
}