package routes

import (
	"backend/handlers"

	"github.com/gofiber/fiber/v2"
)

func Register(app *fiber.App, handler *handlers.Handler) {
	api := app.Group("/api")
	api.Post("/sites", handler.CreateSite)
	api.Get("/sites", handler.ListSites)
	api.Get("/sites/:id", handler.GetSite)
	api.Delete("/sites/:id", handler.DeleteSite)
	api.Patch("/sites/:id", handler.PatchSite)
	api.Get("/list/:siteId", handler.ListHistory)
	api.Get("/changes/:id", handler.GetChange)
	api.Post("/changes/:id/retry", handler.RetryChange)
}
