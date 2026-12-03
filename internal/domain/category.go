package domain

import (
	"errors"
	"strings"
)

// Category represents a product category in the catalog.
type Category struct {
	ID   int64
	Name string
}

// Validate checks whether the category satisfies the domain rules.
func (c Category) Validate() error {
	if c.ID <= 0 {
		return errors.New("category ID must be positive")
	}

	if strings.TrimSpace(c.Name) == "" {
		return errors.New("category name cannot be empty")
	}

	return nil
}
