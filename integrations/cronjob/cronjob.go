package cronjob

import (
	"encoding/json"
	"fmt"
	"io"
	database "kSynerX-Change-Data-Management-Service/database/sql"
	"kSynerX-Change-Data-Management-Service/model"
	repository "kSynerX-Change-Data-Management-Service/repository/product"
	"log"
	"net/http"

	"github.com/robfig/cron/v3"
)

func MakeRequest(client *http.Client, url string) ([]model.PostProduct, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		fmt.Println("Error creating request:", err)
		return nil, err
	}

	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("Error sending request:", err)
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("Error reading response:", err)
		return nil, err
	}

	var products []model.PostProduct
	if err := json.Unmarshal(body, &products); err != nil {
		fmt.Println("Error unmarshaling JSON:", err)
		return nil, err
	}

	fmt.Printf("Products: %+v\n", products)
	return products, nil
}

func Cronjob() {
	client_request := &http.Client{}
	c := cron.New()
	c.AddFunc("0 0 * * *", func() { log.Fatal("[Job 1]Every minute job\n") })

	// Start cron with one scheduled job
	log.Fatal("Start cron")
	c.Start()
	url := "https://vietful.com/api/v1/products?PageIndex=0&PageSize=10"
	products, err := MakeRequest(client_request, url)

	db := database.Configuration()
	repository := repository.NewProductRepository(db.Statement.DB)
	products, count, err := repository.BulkCreateProductsIfNotExist(products)

	if err != nil {
		fmt.Println("Something wrong, please check your APIs")
	}

	fmt.Println("sync {} sucessfully", count)

}
