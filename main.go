package main

import (
	"kSynerX-Change-Data-Management-Service/app"
	database "kSynerX-Change-Data-Management-Service/database/sql"
)

func main() {
	var a app.App
	a.CreateConnection()
	database.Configuration()
	a.Routes()
	a.Run()
}
