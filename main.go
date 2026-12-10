package main

import (
	"github.com/buixuankhai1204/-kSynerX-Change-Data-Management-Service/app"
	"github.com/buixuankhai1204/-kSynerX-Change-Data-Management-Service/database"
)

func main() {
	var a app.App
	a.CreateConnection()
	database.Configuration()
	a.Routes()
	a.Run()
}
