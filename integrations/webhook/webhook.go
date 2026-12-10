package webhook

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
)

type WebhookEvent struct {
	ID            string  `json:"id"`
	Event         string  `json:"event"`
	Timestamp     int64   `json:"timestamp"`
	ORID          int64   `json:"orId"`
	PartnerORCode string  `json:"partnerORCode"`
	ErrorCode     *string `json:"errorCode,omitempty"`
	ErrorMessage  *string `json:"errorMessage,omitempty"`
}

func (e WebhookEvent) IsFailure() bool {
	return e.ErrorCode != nil && *e.ErrorCode != ""
}

func ComputeHash(body []byte, clientSecret string) string {
	mac := hmac.New(sha256.New, []byte(clientSecret))
	mac.Write(body)
	hashBytes := mac.Sum(nil)
	return base64.StdEncoding.EncodeToString(hashBytes)
}

func WebhookHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	payload, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Failed to read body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	secret := os.Getenv("WEBHOOK_SECRET")
	receivedSig := r.Header.Get("x-vf-hmacsha256")
	expectedSig := ComputeHash(payload, secret)

	if receivedSig == "" || !hmac.Equal([]byte(expectedSig), []byte(receivedSig)) {
		log.Println("Webhook verification failed: invalid signature")
		http.Error(w, "Invalid signature", http.StatusUnauthorized)
		return
	}

	var event WebhookEvent
	if err := json.Unmarshal(payload, &event); err != nil {
		http.Error(w, "Invalid JSON payload", http.StatusBadRequest)
		return
	}

	if event.IsFailure() {
		errMsg := ""
		if event.ErrorMessage != nil {
			errMsg = *event.ErrorMessage
		}
		log.Printf(
			"OB Failed [%s] id=%s orId=%d partnerORCode=%s errorCode=%s errorMessage=%q",
			event.Event,
			event.ID,
			event.ORID,
			event.PartnerORCode,
			*event.ErrorCode,
			errMsg,
		)
	} else {
		log.Printf("Hire new events successully!")
		
	}

	w.WriteHeader(http.StatusOK)
}

func main() {
	
}
