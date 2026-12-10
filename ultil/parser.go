package parser

import (
	"encoding/csv"
	"io"
	"kSynerX-Change-Data-Management-Service/model"
	"strconv"
	"strings"
)

func ParseSimpleCSV(r io.Reader) ([]model.SimpleProduct, error) {
	reader := csv.NewReader(r)

	headers, err := reader.Read()
	if err != nil {
		return nil, err
	}

	col := make(map[string]int)
	for i, h := range headers {
		col[strings.ToLower(strings.TrimSpace(h))] = i
	}

	var products []model.SimpleProduct
	for {
		row, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}

		id, _ := strconv.Atoi(row[col["productid"]])
		active, _ := strconv.ParseBool(row[col["isactive"]])
		products = append(products, model.SimpleProduct{
			ProductID:   int32(id),
			SKU:         &row[col["sku"]],
			ProductName: &row[col["productname"]],
			Color:       &row[col["color"]],
			IsActive:    active,
		})
	}

	return products, nil
}
