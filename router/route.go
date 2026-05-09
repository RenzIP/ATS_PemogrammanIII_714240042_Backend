package router

import (
	"ats-freelance-backend/handler"
	"ats-freelance-backend/model"
	"github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App) {
	app.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(model.Response{
			Message: "Welcome to the Freelance Management API",
		})
	})

	freelancers := app.Group("/api/freelancers")
	freelancers.Get("/", handler.GetAllFreelancers)
	freelancers.Get("/:id", handler.GetFreelancerByID)
	freelancers.Post("/", handler.InsertFreelancer)
	freelancers.Put("/:id", handler.UpdateFreelancer)
	freelancers.Delete("/:id", handler.DeleteFreelancer)

	klien := app.Group("/api/klien")
	klien.Get("/", handler.GetAllKlien)
	klien.Get("/:id", handler.GetKlienByID)
	klien.Post("/", handler.InsertKlien)
	klien.Put("/:id", handler.UpdateKlien)
	klien.Delete("/:id", handler.DeleteKlien)

	proyek := app.Group("/api/proyek")
	proyek.Get("/", handler.GetAllProyek)
	proyek.Get("/:id", handler.GetProyekByID)
	proyek.Post("/", handler.InsertProyek)
	proyek.Put("/:id", handler.UpdateProyek)
	proyek.Delete("/:id", handler.DeleteProyek)

	pembayaran := app.Group("/api/pembayaran")
	pembayaran.Get("/", handler.GetAllPembayaran)
	pembayaran.Get("/:id", handler.GetPembayaranByID)
	pembayaran.Post("/", handler.InsertPembayaran)
	pembayaran.Put("/:id", handler.UpdatePembayaran)
	pembayaran.Delete("/:id", handler.DeletePembayaran)
}
