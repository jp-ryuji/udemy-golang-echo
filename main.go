package main

import (
	"udemy-golang-echo/controller"
	"udemy-golang-echo/db"
	"udemy-golang-echo/repository"
	"udemy-golang-echo/router"
	"udemy-golang-echo/usecase"
	"udemy-golang-echo/validator"
)

func main() {
	db := db.NewDB()

	userValidator := validator.NewUserValidator()
	taskValidator := validator.NewTaskValidator()

	// NOTE: コンストラクタ (NewUserRepository) に、db インスタンスを注入している。
	userRepository := repository.NewUserRepository(db)
	taskRepository := repository.NewTaskRepository(db)

	userUsecase := usecase.NewUserUsecase(userRepository, userValidator)
	taskUsecase := usecase.NewTaskUsecase(taskRepository, taskValidator)

	userController := controller.NewUserController(userUsecase)
	taskController := controller.NewTaskController(taskUsecase)

	e := router.NewRouter(userController, taskController)
	e.Logger.Fatal(e.Start(":8080"))
}
