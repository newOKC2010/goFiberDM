package patientEdit

import (
	"strconv"

	"github.com/gofiber/fiber/v2"

	thresholdAlert "dm_backend/src/controllers/alert/threshold"
	authShared "dm_backend/src/controllers/auth/shared"
	addUtils "dm_backend/src/controllers/record/patient/add/utils"
	handler "dm_backend/src/controllers/record/patient/edit/handler"
	service "dm_backend/src/controllers/record/patient/edit/service"
	utils "dm_backend/src/controllers/record/patient/edit/utils"
)

// Edit — patient แก้ record ของตัวเอง (ส่งเฉพาะ field ที่จะแก้)
// PATCH /record/patient/:id
func Edit(c *fiber.Ctx) error {
	claims, ok := c.Locals("claims").(*authShared.DMClaims)
	if !ok || claims == nil {
		return c.Status(401).JSON(utils.Response{Success: false, Message: "ไม่พบ token"})
	}

	recordID, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil || recordID <= 0 {
		return c.Status(400).JSON(utils.Response{Success: false, Message: "id ไม่ถูกต้อง"})
	}

	var req addUtils.AddRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(utils.Response{Success: false, Message: "ข้อมูลไม่ถูกต้อง"})
	}

	if msg := handler.Validate(req); msg != "" {
		return c.Status(400).JSON(utils.Response{Success: false, Message: msg})
	}

	found, recAt, err := service.Update(claims.ID, recordID, req)
	if err != nil {
		return c.Status(500).JSON(utils.Response{Success: false, Message: "แก้ไขไม่สำเร็จ"})
	}
	if !found {
		return c.Status(404).JSON(utils.Response{Success: false, Message: "ไม่พบข้อมูล"})
	}

	// ค่าเกินเกณฑ์ → แจ้ง staff/admin ทาง email + LINE (goroutine ไม่ block)
	thresholdAlert.Notify(thresholdAlert.AlertInfo{
		UserID:     claims.ID,
		BloodSugar: req.BloodSugar,
		MealTiming: req.MealTiming,
		Systolic:   req.Systolic,
		Diastolic:  req.Diastolic,
		RecordedAt: recAt,
	})

	return c.JSON(utils.Response{Success: true, Message: "แก้ไขข้อมูลสำเร็จ"})
}
