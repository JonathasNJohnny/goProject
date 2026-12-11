package main

import "github.com/JonathasNJohnny/goProject/src/configuration/rest_err"

func test(message string) (err *rest_err.RestErr) {
	return rest_err.NewBadRequestError(message)
}