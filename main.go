package main

import (
	"admin_system/api"
	"admin_system/db"
	_ "admin_system/docs"
	"admin_system/models"
	"admin_system/pages"
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/swagger"
)

// @title Admin System API
// @version 1.0
// @description API documentation for Admin System GoFiber service.
// @host localhost:3000
// @BasePath /
func main() {
	app := fiber.New()

	database, err := db.Connect()
	if err != nil {
		log.Fatal(err)
	}

	// Example data
	partners := []models.Partner{
		{Initials: "BS", Name: "Budi Santoso", Email: "budi.santoso@example.com", ID: "P-10234", Role: "Driver", Status: "Active", StatusClass: "active", Location: "Jakarta, Indonesia", JoinDate: "Jan 15, 2023"},
		{Initials: "SA", Name: "Siti Aminah", Email: "siti.amina@example.com", ID: "P-10235", Role: "Cleaner", Status: "Pending", StatusClass: "pending", Location: "Bandung, Indonesia", JoinDate: "Feb 02, 2023"},
		{Initials: "AP", Name: "Agus Pratama", Email: "agus.p@example.com", ID: "P-10236", Role: "Driver", Status: "Inactive", StatusClass: "inactive", Location: "Surabaya, Indonesia", JoinDate: "Dec 10, 2022"},
		{Initials: "DL", Name: "Dewi Lestari", Email: "dewi.l@example.com", ID: "P-10237", Role: "Technician", Status: "Active", StatusClass: "active", Location: "Jakarta, Indonesia", JoinDate: "Mar 05, 2023"},
		{Initials: "RH", Name: "Rizky Hidayat", Email: "rizky.h@example.com", ID: "P-10238", Role: "Driver", Status: "Suspended", StatusClass: "suspended", Location: "Yogyakarta, Indonesia", JoinDate: "Mar 12, 2023"},
	}
	log.Printf("Sample partners: %+v", partners)

	defer database.Close()

	// Serve static files (CSS)
	app.Static("/static", "./static")

	app.Get("/", func(c *fiber.Ctx) error {
		c.Set("Content-Type", "text/html; charset=utf-8")
		return pages.PartnersPage(partners, 1, 1).Render(c.Context(), c.Response().BodyWriter())
	})

	app.Get("/mitra", api.GetMitra(database))

	// Swagger docs endpoint
	app.Get("/swagger/*", swagger.HandlerDefault)

	log.Fatal(app.Listen(":3000"))
}
