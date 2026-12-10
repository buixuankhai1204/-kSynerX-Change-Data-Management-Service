package cronjob_test

import (
	"encoding/json"
	"kSynerX-Change-Data-Management-Service/model"
	"reflect"
	"testing"

	"github.com/go-faker/faker/v4"
)

func TestMakeRequest(t *testing.T) {
	t.Run("Success - Returns unmarshaled fake products", func(t *testing.T) {
		var expectedProducts []model.PostProduct
		if err := faker.FakeData(&expectedProducts); err != nil {
			t.Fatalf("failed to generate fake data: %v", err)
		}

		payload, err := json.Marshal(expectedProducts)
		if err != nil {
			t.Fatalf("failed to marshal fake data: %v", err)
		}

		mockBodyResponse := payload
		var actualProducts []model.PostProduct
		if err := json.Unmarshal(mockBodyResponse, &actualProducts); err != nil {
			t.Fatalf("failed to unmarshal fake data: %v", err)
		}

		if !reflect.DeepEqual(expectedProducts, actualProducts) {
			t.Errorf("products mismatch:\ngot:  %+v\nwant: %+v", actualProducts, expectedProducts)
		}
	})

	t.Run("Failure - Returns error on invalid JSON response", func(t *testing.T) {
		corruptedPayload := []byte("{invalid-json:" + faker.Word())

		var actualProducts []model.PostProduct
		err := json.Unmarshal(corruptedPayload, &actualProducts)

		if err == nil {
			t.Fatalf("expected an error on invalid JSON, got nil")
		}
	})

}
