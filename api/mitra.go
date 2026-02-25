package api

import (
	"database/sql"

	"github.com/gofiber/fiber/v2"
)

type FieldWorker struct {
	ID                           int     `json:"id"`
	FullName                     string  `json:"full_name"`
	DisplayName                  string  `json:"display_name"`
	IDCardNumber                 string  `json:"id_card_number"`
	PhoneNumber                  string  `json:"phone_number"`
	BirthPlace                   string  `json:"birth_place"`
	BirthDate                    string  `json:"birth_date"`
	Address                      string  `json:"address"`
	DomicileAddress              string  `json:"domicile_address"`
	Gender                       string  `json:"gender"`
	MaritalStatus                string  `json:"marital_status"`
	Religion                     string  `json:"religion"`
	BloodType                    string  `json:"blood_type"`
	TertiaryEducation            string  `json:"tertiary_education"`
	BankID                       int     `json:"bank_id"`
	BankAccountName              string  `json:"bank_account_name"`
	BankAccountNumber            string  `json:"bank_account_number"`
	EmergencyContactName         string  `json:"emergency_contact_name"`
	EmergencyContactNumber       string  `json:"emergency_contact_number"`
	EmergencyContactRelationship string  `json:"emergency_contact_relationship"`
	EmergencyContactAddress      string  `json:"emergency_contact_address"`
	BPJSKetenagakerjaanNumber    string  `json:"bpjs_ketenagakerjaan_number"`
	BPJSKesehatanNumber          string  `json:"bpjs_kesehatan_number"`
	NPWPNumber                   string  `json:"npwp_number"`
	PTKPStatus                   string  `json:"ptkp_status"`
	IDCardPhoto                  string  `json:"id_card_photo"`
	SelfPhoto                    string  `json:"self_photo"`
	LicensePhoto                 string  `json:"license_photo"`
	WasteFacilityID              int     `json:"waste_facility_id"`
	FieldWorkerOccupationID      int     `json:"field_worker_occupation_id"`
	WageMethod                   string  `json:"wage_method"`
	WagePeriod                   string  `json:"wage_period"`
	DailyWage                    float64 `json:"daily_wage"`
	MonthlyWage                  float64 `json:"monthly_wage"`
	OvertimeWage                 float64 `json:"overtime_wage"`
	AttendanceBonus              float64 `json:"attendance_bonus"`
	PerformanceBonus             float64 `json:"performance_bonus"`
	Dayoff                       string  `json:"dayoff"`
	JoinDate                     string  `json:"join_date"`
	TerminationDate              string  `json:"termination_date"`
	SPStatus                     string  `json:"sp_status"`
	MitraStatus                  string  `json:"mitra_status"`
	CreatedAt                    string  `json:"created_at"`
	UpdatedAt                    string  `json:"updated_at"`
	MigratedAt                   string  `json:"migrated_at"`
	OrganizationID               int     `json:"organization_id"`
	PayrollPaymentMethod         string  `json:"payroll_payment_method"`
}

// GetMitra godoc
// @Summary Get all mitra
// @Description Get list of mitra (field workers)
// @Tags mitra
// @Produce json
// @Success 200 {array} api.FieldWorker
// @Router /mitra [get]
func GetMitra(db *sql.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		query := `SELECT id, full_name, display_name, id_card_number, phone_number, birth_place, birth_date, address, domicile_address, gender, marital_status, religion, blood_type, tertiary_education, bank_id, bank_account_name, bank_account_number, emergency_contact_name, emergency_contact_number, emergency_contact_relationship, emergency_contact_address, bpjs_ketenagakerjaan_number, bpjs_kesehatan_number, npwp_number, ptkp_status, id_card_photo, self_photo, license_photo, waste_facility_id, field_worker_occupation_id, wage_method, wage_period, daily_wage, monthly_wage, overtime_wage, attendance_bonus, performance_bonus, dayoff, join_date, termination_date, sp_status, mitra_status, created_at, updated_at, migrated_at, organization_id, payroll_payment_method FROM field_workers`
		rows, err := db.Query(query)
		if err != nil {
			return c.Status(500).SendString(err.Error())
		}
		defer rows.Close()

		var workers []FieldWorker
		for rows.Next() {
			var w FieldWorker
			err := rows.Scan(
				&w.ID,
				&w.FullName,
				&w.DisplayName,
				&w.IDCardNumber,
				&w.PhoneNumber,
				&w.BirthPlace,
				&w.BirthDate,
				&w.Address,
				&w.DomicileAddress,
				&w.Gender,
				&w.MaritalStatus,
				&w.Religion,
				&w.BloodType,
				&w.TertiaryEducation,
				&w.BankID,
				&w.BankAccountName,
				&w.BankAccountNumber,
				&w.EmergencyContactName,
				&w.EmergencyContactNumber,
				&w.EmergencyContactRelationship,
				&w.EmergencyContactAddress,
				&w.BPJSKetenagakerjaanNumber,
				&w.BPJSKesehatanNumber,
				&w.NPWPNumber,
				&w.PTKPStatus,
				&w.IDCardPhoto,
				&w.SelfPhoto,
				&w.LicensePhoto,
				&w.WasteFacilityID,
				&w.FieldWorkerOccupationID,
				&w.WageMethod,
				&w.WagePeriod,
				&w.DailyWage,
				&w.MonthlyWage,
				&w.OvertimeWage,
				&w.AttendanceBonus,
				&w.PerformanceBonus,
				&w.Dayoff,
				&w.JoinDate,
				&w.TerminationDate,
				&w.SPStatus,
				&w.MitraStatus,
				&w.CreatedAt,
				&w.UpdatedAt,
				&w.MigratedAt,
				&w.OrganizationID,
				&w.PayrollPaymentMethod,
			)
			if err != nil {
				return c.Status(500).SendString(err.Error())
			}
			workers = append(workers, w)
		}
		return c.JSON(workers)
	}
}
