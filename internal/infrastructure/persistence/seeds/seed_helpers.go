package seeds

import (
	"github.com/shopspring/decimal"
)

// Helper functions compartidas entre todos los seeds

// stringPtr crea un puntero a string
func stringPtr(s string) *string {
	return &s
}

// intPtr crea un puntero a int
func intPtr(i int) *int {
	return &i
}

// int64Ptr crea un puntero a int64
func int64Ptr(i int64) *int64 {
	return &i
}

// decimalPtr crea un puntero a decimal desde un string
func decimalPtr(s string) *decimal.Decimal {
	d, _ := decimal.NewFromString(s)
	return &d
}