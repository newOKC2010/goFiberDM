package communityCheck

import (
	"strings"

	"github.com/gofiber/fiber/v2"

	authShared "dm_backend/src/controllers/auth/shared"
	service "dm_backend/src/controllers/record/community/check/service"
	utils "dm_backend/src/controllers/record/community/check/utils"
)

// GET /record/community/check-cid?cid=...
// ตรวจสอบ CID ก่อนที่เจ้าหน้าที่จะบันทึก record ให้ผู้ป่วย
func CheckCID(c *fiber.Ctx) error {
	_ = c.Locals("claims").(*authShared.DMClaims)

	cid := strings.TrimSpace(c.Query("cid"))
	if cid == "" || len(cid) != 13 {
		return c.Status(400).JSON(utils.CheckResponse{Success: false, Message: "เลขบัตรประชาชนต้องมี 13 หลัก"})
	}

	// ตรวจ dm_staff ก่อน
	isStaff, err := service.CIDExistsInStaff(cid)
	if err != nil {
		return c.Status(500).JSON(utils.CheckResponse{Success: false, Message: "ระบบขัดข้อง"})
	}
	if isStaff {
		return c.Status(400).JSON(utils.CheckResponse{Success: false, Message: "ไม่สามารถลงข้อมูลให้คนนี้ได้ เนื่องจากเป็นเจ้าหน้าที่"})
	}

	// ตรวจ dm_patient
	result, err := service.GetPatientByCID(cid)
	if err != nil {
		return c.Status(500).JSON(utils.CheckResponse{Success: false, Message: "ระบบขัดข้อง"})
	}
	if result == nil {
		return c.Status(404).JSON(utils.CheckResponse{Success: false, Message: "คนไข้คนนี้ยังไม่ถูกลงทะเบียน กรุณาลงทะเบียนให้คนไข้ก่อน"})
	}
	if result.HasEmail {
		return c.Status(400).JSON(utils.CheckResponse{Success: false, Message: "ไม่สามารถลงข้อมูลให้คนนี้ได้ เนื่องจากเจ้าตัวสามารถลงเองได้"})
	}

	// email = NULL → staff เคยลงทะเบียนให้ไว้แล้ว สามารถเพิ่ม record ได้เลย
	return c.Status(400).JSON(utils.CheckResponse{Success: false, Message: "คนไข้มีการลงทะเบียนแล้ว สามารถเพิ่มข้อมูลได้เลย"})
}
