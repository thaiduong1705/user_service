package main

import (
	"user_service/internal/infrastructure"
)

// @title User Service API
// @version         1.0
// @description     API for user registration, login and profile
// @BasePath /
// @securityDefinitions.apikey  BearerAuth
// @in                          header
// @name                        Authorization
// @description                 Enter "Bearer <access token>", using the token returned by /v1/users/login.
func main() {

	engine, err := infrastructure.CreateApiEngine()
	if err != nil {
		panic(err)
	}

	if err = engine.Start(); err != nil {
		panic(err)
	}
}
