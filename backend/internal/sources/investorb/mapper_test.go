package investrb

import "testing"

func TestCategoryCodeForSupportType(t *testing.T) {
	tests := []struct {
		supportType string
		want        string
	}{
		{"692", "grant"},
		{"694", "tax_benefit"},
		{"2990", "rent_benefit"},
		{"693", "credit_guarantee"},
		{"679", "consulting"},
		{"2987", "training"},
		{"2988", "leasing"},
		{"2989", "export"},
		{"2991", "certification"},
		{"", "other_support"},
		{"unknown", "other_support"},
	}

	for _, test := range tests {
		t.Run(test.supportType, func(t *testing.T) {
			got := CategoryCodeForSupportType(test.supportType)

			if got != test.want {
				t.Errorf(
					"CategoryCodeForSupportType(%q) = %s, want %s",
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
