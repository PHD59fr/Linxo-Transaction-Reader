package models

// Transaction represents a single bank transaction exported from Linxo.
type Transaction struct {
	ID           string `json:"id"`
	From         string `json:"from"`
	Category     string `json:"category,omitempty"`
	Amount       string `json:"amount"`
	Date         string `json:"date"`
	Note         string `json:"note,omitempty"`
	Account      string `json:"account,omitempty"`
	Connection   string `json:"connection,omitempty"`
	ChequeNumber string `json:"cheque_number,omitempty"`
	Labels       string `json:"labels,omitempty"`
}
