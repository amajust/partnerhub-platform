package api

// FieldWorker example for Swagger
// @Description FieldWorker represents a mitra (field worker)
type FieldWorkerSwagger struct {
	ID                           int     `json:"id" example:"1"`
	FullName                     string  `json:"full_name" example:"John Doe"`
	DisplayName                  string  `json:"display_name" example:"John"`
	IDCardNumber                 string  `json:"id_card_number" example:"1234567890"`
	PhoneNumber                  string  `json:"phone_number" example:"08123456789"`
	BirthPlace                   string  `json:"birth_place" example:"Jakarta"`
	BirthDate                    string  `json:"birth_date" example:"1990-01-01"`
	Address                      string  `json:"address" example:"Jl. Sudirman No.1"`
	DomicileAddress              string  `json:"domicile_address" example:"Jl. Thamrin No.2"`
	Gender                       string  `json:"gender" example:"male"`
	MaritalStatus                string  `json:"marital_status" example:"single"`
	Religion                     string  `json:"religion" example:"Islam"`
	BloodType                    string  `json:"blood_type" example:"O"`
	TertiaryEducation            string  `json:"tertiary_education" example:"S1"`
	BankID                       int     `json:"bank_id" example:"1"`
	BankAccountName              string  `json:"bank_account_name" example:"John Doe"`
	BankAccountNumber            string  `json:"bank_account_number" example:"9876543210"`
	EmergencyContactName         string  `json:"emergency_contact_name" example:"Jane Doe"`
	EmergencyContactNumber       string  `json:"emergency_contact_number" example:"08129876543"`
	EmergencyContactRelationship string  `json:"emergency_contact_relationship" example:"Wife"`
	EmergencyContactAddress      string  `json:"emergency_contact_address" example:"Jl. Merdeka No.3"`
	BPJSKetenagakerjaanNumber    string  `json:"bpjs_ketenagakerjaan_number" example:"BPJS123"`
	BPJSKesehatanNumber          string  `json:"bpjs_kesehatan_number" example:"BPJS456"`
	NPWPNumber                   string  `json:"npwp_number" example:"NPWP789"`
	PTKPStatus                   string  `json:"ptkp_status" example:"TK/0"`
	IDCardPhoto                  string  `json:"id_card_photo" example:"url-to-photo"`
	SelfPhoto                    string  `json:"self_photo" example:"url-to-photo"`
	LicensePhoto                 string  `json:"license_photo" example:"url-to-photo"`
	WasteFacilityID              int     `json:"waste_facility_id" example:"2"`
	FieldWorkerOccupationID      int     `json:"field_worker_occupation_id" example:"3"`
	WageMethod                   string  `json:"wage_method" example:"monthly"`
	WagePeriod                   string  `json:"wage_period" example:"2024-02"`
	DailyWage                    float64 `json:"daily_wage" example:"100000"`
	MonthlyWage                  float64 `json:"monthly_wage" example:"3000000"`
	OvertimeWage                 float64 `json:"overtime_wage" example:"50000"`
	AttendanceBonus              float64 `json:"attendance_bonus" example:"200000"`
	PerformanceBonus             float64 `json:"performance_bonus" example:"300000"`
	Dayoff                       string  `json:"dayoff" example:"Sunday"`
	JoinDate                     string  `json:"join_date" example:"2022-01-01"`
	TerminationDate              string  `json:"termination_date" example:"2025-01-01"`
	SPStatus                     string  `json:"sp_status" example:"active"`
	MitraStatus                  string  `json:"mitra_status" example:"active"`
	CreatedAt                    string  `json:"created_at" example:"2022-01-01T00:00:00Z"`
	UpdatedAt                    string  `json:"updated_at" example:"2022-01-02T00:00:00Z"`
	MigratedAt                   string  `json:"migrated_at" example:"2022-01-03T00:00:00Z"`
	OrganizationID               int     `json:"organization_id" example:"1"`
	PayrollPaymentMethod         string  `json:"payroll_payment_method" example:"transfer"`
}
