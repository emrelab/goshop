package domain

import (
	"errors"
	"strings"
)

// Product represents an item in the product catalog.
type Product struct {
	ID              int64
	Name            string
	Description     string
	PriceMinorUnits int64
	Stock           int64
	CategoryID      int64
	IsActive        bool
}

// Validate checks whether the product satisfies the domain rules.
func (p Product) Validate() error {
	if p.ID <= 0 {
		return errors.New("product ID must be positive")
	}
	if strings.TrimSpace(p.Name) == "" {
		return errors.New("product name cannot be empty")
	}
	if p.PriceMinorUnits <= 0 {
		return errors.New("product price must be positive")
	}
	if p.Stock < 0 {
		return errors.New("product stock cannot be negative")
	}
	if p.CategoryID <= 0 {
		return errors.New("category ID must be positive")
	}

	return nil
}
