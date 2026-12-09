package investrb

import "testing"

func TestCategoryIDForSupportType(t *testing.T) {
	tests := []struct {
		supportType string
		want        int
	}{
		{"692", 6},
		{"694", 7},
		{"2990", 8},
		{"693", 9},
		{"679", 10},
		{"2987", 11},
		{"2988", 12},
		{"2989", 13},
		{"2991", 14},
		{"", 15},
		{"unknown", 15},
	}

	for _, test := range tests {
		t.Run(test.supportType, func(t *testing.T) {
			got := CategoryIDForSupportType(test.supportType)

			if got != test.want {
				t.Errorf(
					"CategoryIDForSupportType(%q) = %d, want %d",
					test.supportType,
					got,
					test.want,
				)
			}
		})
	}
}

func TestToSupportDetailsPreservesSupportType(t *testing.T) {
	item := Opportunity{
		ExternalID:  "test-001",
		SupportType: "692",
		Details:     nil,
	}

	got, err := ToSupportDetails(item)
	if err != nil {
		t.Fatalf("ToSupportDetails returned error: %v", err)
	}

	if got.SupportType == nil {
		t.Fatal("SupportType is nil")
	}

	if *got.SupportType != "692" {
		t.Errorf("SupportType = %q, want %q", *got.SupportType, "692")
	}

	if got.Industries == nil {
		t.Error("Industries should be an empty slice, not nil")
	}
}
