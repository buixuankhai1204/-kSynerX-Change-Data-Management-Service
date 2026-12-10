package model

type WebhookEvent struct {
	ID            string  `json:"id"`
	Event         string  `json:"event"`
	Timestamp     int64   `json:"timestamp"`
	ORID          int64   `json:"orId"`
	PartnerORCode string  `json:"partnerORCode"`
	ErrorCode     *string `json:"errorCode,omitempty"`
	ErrorMessage  *string `json:"errorMessage,omitempty"`
}
