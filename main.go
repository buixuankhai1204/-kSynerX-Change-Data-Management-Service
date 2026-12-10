package main

import (
	"kSynerX-Change-Data-Management-Service/app"
	cronjob "kSynerX-Change-Data-Management-Service/integrations/cronjob"
	webhook "kSynerX-Change-Data-Management-Service/integrations/webhook"

	"net/http"
)

func main() {
	var a app.App
	a.CreateConnection()
	http.HandleFunc("/webhooks", webhook.WebhookHandler)
	cronjob.Cronjob()

	a.Routes()
	a.Run()
}
