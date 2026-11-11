package routes

import (
	"github.com/gofiber/fiber/v2"

	communityAdd   "dm_backend/src/controllers/record/community/add"
	communityCheck "dm_backend/src/controllers/record/community/check"
	communityEdit  "dm_backend/src/controllers/record/community/edit"
	communityView  "dm_backend/src/controllers/record/community/view"
	mw "dm_backend/src/middleware"
)

func SetupCommunityRoutes(app fiber.Router) {
	record := app.Group("/record/community", mw.AuthGuard("community", "hospital", "admin"))
	record.Get("",            communityView.GetRecord)
	record.Get("/check-cid",  communityCheck.CheckCID)
	record.Post("",           communityAdd.AddRecord)
	record.Patch("/:id",      communityEdit.EditRecord)
}
