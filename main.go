package main

import (
	"kSynerX-Change-Data-Management-Service/app"
	database "kSynerX-Change-Data-Management-Service/database/sql"
	cronjob "kSynerX-Change-Data-Management-Service/integrations/cronjob"
)

func main() {
	var a app.App
	a.CreateConnection()
	database.Configuration()
	cronjob.Cronjob()
	a.Routes()
	a.Run()
}
