package models

type CardInfo struct {
	Object           string    `json:"object"`
	ID              string    `json:"id"`
	Livemode        bool      `json:"livemode"`
	Location        *string   `json:"location"`
	Deleted         bool      `json:"deleted"`
	Street1         *string   `json:"street1"`
	Street2         *string   `json:"street2"`
	City            *string   `json:"city"`
	State           *string   `json:"state"`
	PhoneNumber     *string   `json:"phone_number"`
	PostalCode      *string   `json:"postal_code"`
	Country         string    `json:"country"`
	Financing       string    `json:"financing"`
	Bank            string    `json:"bank"`
	Brand           string    `json:"brand"`
	Fingerprint     string    `json:"fingerprint"`
	FirstDigits     *string   `json:"first_digits"`
	LastDigits      string    `json:"last_digits"`
	Name            string    `json:"name"`
	ExpirationMonth int       `json:"expiration_month"`
	ExpirationYear  int       `json:"expiration_year"`
	CreatedAt       string    `json:"created_at"`
 }
 
 type TokenResponse struct {
	Object       string    `json:"object"`
	ID           string    `json:"id"`
	Livemode     bool      `json:"livemode"`
	Location     string    `json:"location"`
	Used         bool      `json:"used"`
	ChargeStatus string    `json:"charge_status"`
	Card         CardInfo  `json:"card"`
	CreatedAt    string    `json:"created_at"`
 }