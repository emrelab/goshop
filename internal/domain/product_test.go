package domain

import "testing"

func TestProductValidate(t *testing.T) {
	tests := []struct {
		name    string
		product Product
		wantErr bool
	}{
		{
			name:    "valid product",
			product: Product{ID: 1, Name: "Mouse", Description: "description", PriceMinorUnits: 100, Stock: 10, CategoryID: 1, IsActive: true},
			wantErr: false,
		},
		{
			name:    "zero ID",
			product: Product{ID: 0, Name: "Mouse", Description: "description", PriceMinorUnits: 100, Stock: 10, CategoryID: 1, IsActive: true},
			wantErr: true,
		},
		{
			name:    "negative ID",
			product: Product{ID: -1, Name: "Mouse", Description: "description", PriceMinorUnits: 100, Stock: 10, CategoryID: 1, IsActive: true},
			wantErr: true,
		},
		{
			name:    "empty name",
			product: Product{ID: 1, Name: "", Description: "description", PriceMinorUnits: 100, Stock: 10, CategoryID: 1, IsActive: true},
			wantErr: true,
		},
		{
			name:    "whitespace name",
			product: Product{ID: 1, Name: "   ", Description: "description", PriceMinorUnits: 100, Stock: 10, CategoryID: 1, IsActive: true},
			wantErr: true,
		},
		{
			name:    "zero price",
			product: Product{ID: 1, Name: "Mouse", Description: "description", PriceMinorUnits: 0, Stock: 10, CategoryID: 1, IsActive: true},
			wantErr: true,
		},
		{
			name:    "negative price",
			product: Product{ID: 1, Name: "Mouse", Description: "description", PriceMinorUnits: -100, Stock: 10, CategoryID: 1, IsActive: true},
			wantErr: true,
		},
		{
			name:    "zero stock",
			product: Product{ID: 1, Name: "Mouse", Description: "description", PriceMinorUnits: 100, Stock: 0, CategoryID: 1, IsActive: true},
			wantErr: false,
		},
		{
			name:    "negative stock",
			product: Product{ID: 1, Name: "Mouse", Description: "description", PriceMinorUnits: 100, Stock: -10, CategoryID: 1, IsActive: true},
			wantErr: true,
		},
		{
			name:    "zero CategoryID",
			product: Product{ID: 1, Name: "Mouse", Description: "description", PriceMinorUnits: 100, Stock: 10, CategoryID: 0, IsActive: true},
			wantErr: true,
		},
		{
			name:    "negative CategoryID",
			product: Product{ID: 1, Name: "Mouse", Description: "description", PriceMinorUnits: 100, Stock: 10, CategoryID: -1, IsActive: true},
			wantErr: true,
		},
		{
			name:    "inactive product",
			product: Product{ID: 1, Name: "Mouse", Description: "description", PriceMinorUnits: 100, Stock: 10, CategoryID: 1, IsActive: false},
			wantErr: false,
		},
		{
			name:    "empty description",
			product: Product{ID: 1, Name: "Mouse", Description: "", PriceMinorUnits: 100, Stock: 10, CategoryID: 1, IsActive: true},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.product.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
