package main

import (
	"fmt"
	"udemy-golang-echo/db"
	"udemy-golang-echo/model"
)

func main() {
	dbConn := db.NewDB()
	defer fmt.Println("Successfully Migrated")
	defer db.CloseDB(dbConn)
	dbConn.AutoMigrate(&model.User{}, &model.Task{})
}
