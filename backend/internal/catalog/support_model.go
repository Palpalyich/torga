package catalog

type SupportDetails struct {
	SupportType          *string           `json:"support_type"`
	AmountMax            *float64          `json:"amount_max"`
	Industries           []string          `json:"industries"`
	BusinessStages       []string          `json:"business_stages"`
	Recipients           *string           `json:"recipients"`
	Conditions           *string           `json:"conditions"`
	Requirements         *string           `json:"requirements"`
	ApplicationProcedure *string           `json:"application_procedure"`
	Documents            *string           `json:"documents"`
	LegalBasis           *string           `json:"legal_basis"`
	Operator             *string           `json:"operator"`
	Territory            *string           `json:"territory"`
	CategoryCodes        []string          `json:"category_codes"`
	Contacts             map[string]string `json:"contacts"`
}
