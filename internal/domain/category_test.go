package domain

import "testing"

func TestCategoryValidate(t *testing.T) {
	tests := []struct {
		name     string
		category Category
		wantErr  bool
	}{
		{
			name:     "valid category",
			category: Category{ID: 1, Name: "Keyboards"},
			wantErr:  false,
		},
		{
			name:     "zero ID",
			category: Category{ID: 0, Name: "Keyboards"},
			wantErr:  true,
		},
		{
			name:     "negative ID",
			category: Category{ID: -1, Name: "Keyboards"},
			wantErr:  true,
		},
		{
			name:     "empty name",
			category: Category{ID: 1, Name: ""},
			wantErr:  true,
		},
		{
			name:     "whitespace name",
			category: Category{ID: 1, Name: "   "},
			wantErr:  true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.category.Validate()

			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
