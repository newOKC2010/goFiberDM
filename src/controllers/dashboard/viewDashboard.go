package dashboard

import (
	"log"
	"regexp"
	"strconv"

	"github.com/gofiber/fiber/v2"

	authShared "dm_backend/src/controllers/auth/shared"
	handler "dm_backend/src/controllers/dashboard/handler"
	service "dm_backend/src/controllers/dashboard/service"
	utils "dm_backend/src/controllers/dashboard/utils"
	loadEnv "dm_backend/src/loadenv"
)

var cidRegex = regexp.MustCompile(`^\d{13}$`)

// View — admin ดู dashboard ภาพรวม: การ์ดสรุป + ค่าผิดปกติล่าสุด
// GET /dashboard?limit=10
func View(c *fiber.Ctx) error {
	limit, _ := strconv.Atoi(c.Query("limit", "10"))
	if limit <= 0 || limit > 50 {
		limit = 10
	}

	summary, err := service.GetSummary()
	if err == nil {
		th := loadEnv.LoadThreshold()
		var res = utils.Response{
			Success: true, Summary: summary,
			Threshold: &utils.Threshold{
				SugarLow: th.SugarLow, SugarHigh: th.SugarHigh,
				Systolic: th.SystolicHigh, Diastolic: th.DiastolicHigh,
			},
		}
		if res.Abnormal, err = service.GetAbnormal(limit); err == nil {
			return c.JSON(res)
		}
	}
	log.Printf("[dashboard] error: %v", err)
	return c.Status(500).JSON(utils.Response{Success: false, Message: "ระบบขัดข้อง"})
}

// Patients — รายชื่อผู้ป่วยที่มี record (ตัวเลือกสำหรับดูแนวโน้มรายบุคคล)
// GET /dashboard/patients
func Patients(c *fiber.Ctx) error {
	list, err := service.GetPatients()
	if err != nil {
		log.Printf("[dashboard/patients] error: %v", err)
		return c.Status(500).JSON(utils.PatientsResponse{Success: false, Message: "ระบบขัดข้อง"})
	}
	return c.JSON(utils.PatientsResponse{Success: true, Patients: list})
}

// Trend — แนวโน้มรายวันของผู้ป่วย 1 คน: น้ำตาล + ความดัน + น้ำหนัก + รอบเอว
// GET /dashboard/trend?cid=1234567890123&date_from=DD-MM-YYYY&date_to=DD-MM-YYYY
// admin เลือกผู้ป่วยด้วย cid — patient/staff บังคับดูของตัวเอง (cid ถูกเมิน)
func Trend(c *fiber.Ctx) error {
	fail := func(status int, msg string) error {
		return c.Status(status).JSON(utils.TrendResponse{Success: false, Message: msg})
	}
	claims, ok := c.Locals("claims").(*authShared.DMClaims)
	if !ok || claims == nil {
		return fail(401, "ไม่พบข้อมูลผู้ใช้")
	}
	from, to, msg := handler.ParseRange(c.Query("date_from"), c.Query("date_to"))
	if msg != "" {
		return fail(400, msg)
	}

	var userID int64
	var patient *utils.Patient
	var err error
	if claims.Role == "admin" {
		cid := c.Query("cid")
		if !cidRegex.MatchString(cid) {
			return fail(400, "กรุณาระบุเลขบัตรประชาชน 13 หลัก")
		}
		userID, patient, err = service.FindPatient(cid)
		if err == nil && patient == nil {
			return fail(404, "ไม่พบผู้ป่วยเลขบัตรประชาชนนี้")
		}
	} else {
		userID = claims.ID
		patient, err = service.GetSelfPatient(claims.ID)
	}
	if err == nil {
		var trend []utils.TrendRow
		var points []utils.TrendPoint
		if trend, err = service.GetTrend(userID, from, to); err == nil {
			if points, err = service.GetTrendPoints(userID, from, to); err == nil {
				return c.JSON(utils.TrendResponse{
					Success: true, Patient: patient, Trend: trend, Points: points,
				})
			}
		}
	}
	log.Printf("[dashboard/trend] error: %v", err)
	return fail(500, "ระบบขัดข้อง")
}
