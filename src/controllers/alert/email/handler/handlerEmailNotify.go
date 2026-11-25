package handlerEmailAlert

import (
	"fmt"
	"strings"
)

// แจ้ง admin เมื่อมีผู้ใช้ลงทะเบียนใหม่
func CreateUserRegisterEmailHTML(fullName, role string) string {
	roleLabel := "ผู้ป่วย"
	note := "บัญชีใช้งานได้ทันที"
	noteColor := "#6b7280"
	if role == "staff" {
		roleLabel = "เจ้าหน้าที่"
		note = "กรุณาเข้าสู่ระบบเพื่ออนุมัติบัญชี"
		noteColor = "#dc2626"
	}
	return fmt.Sprintf(`
<div style="font-family:sans-serif;max-width:480px;margin:auto;padding:24px;border:1px solid #e5e7eb;border-radius:8px">
  <h2 style="color:#1d4ed8;margin:0 0 16px">แจ้งเตือน: มีผู้ใช้ลงทะเบียนใหม่</h2>
  <p><b>ชื่อ:</b> %s</p>
  <p><b>ประเภท:</b> %s</p>
  <p style="color:%s;font-size:13px">%s</p>
</div>`, fullName, roleLabel, noteColor, note)
}

// แจ้ง staff+admin เมื่อค่าเกินเกณฑ์
func CreateThresholdAlertEmailHTML(patientCID, alertType, value, recordedAt, recorderName string) string {
	color := "#dc2626"
	value = strings.ReplaceAll(value, "\n", "<br>")
	return fmt.Sprintf(`
<div style="font-family:sans-serif;max-width:480px;margin:auto;padding:24px;border:1px solid #fca5a5;border-radius:8px;background:#fff7f7">
  <h2 style="color:%s;margin:0 0 16px">⚠️ แจ้งเตือนค่าผิดปกติ</h2>
  <p><b>ผู้ป่วย:</b> %s</p>
  <p><b>ประเภทการแจ้งเตือน:</b> %s</p>
  <p><b>ค่าที่ตรวจพบ:</b> %s</p>
  <p><b>วันที่/เวลา:</b> %s</p>
  <p><b>บันทึกโดย:</b> %s</p>
  <p style="color:#6b7280;font-size:13px">กรุณาตรวจสอบและติดตามผู้ป่วยโดยด่วน</p>
</div>`, color, patientCID, alertType, value, recordedAt, recorderName)
}

// แจ้ง staff เมื่อได้รับอนุมัติ
func CreateStaffApprovedEmailHTML(staffName string) string {
	return fmt.Sprintf(`
<div style="font-family:sans-serif;max-width:480px;margin:auto;padding:24px;border:1px solid #e5e7eb;border-radius:8px">
  <h2 style="color:#16a34a;margin:0 0 16px">บัญชีของคุณได้รับการอนุมัติแล้ว</h2>
  <p>เรียน คุณ%s</p>
  <p>บัญชีของคุณในระบบติดตามเบาหวาน DM ได้รับการอนุมัติเรียบร้อยแล้ว</p>
  <p>สามารถเข้าสู่ระบบได้ทันที</p>
</div>`, staffName)
}

// แจ้งผู้ใช้เมื่อถูกระงับบัญชี
func CreateStaffSuspendedEmailHTML(staffName string) string {
	return fmt.Sprintf(`
<div style="font-family:sans-serif;max-width:480px;margin:auto;padding:24px;border:1px solid #fca5a5;border-radius:8px;background:#fff7f7">
  <h2 style="color:#dc2626;margin:0 0 16px">บัญชีของคุณถูกระงับการใช้งาน</h2>
  <p>เรียน คุณ%s</p>
  <p>บัญชีของคุณในระบบติดตามเบาหวาน DM ถูกระงับการใช้งานชั่วคราว</p>
  <p style="color:#6b7280;font-size:13px">หากมีข้อสงสัยกรุณาติดต่อผู้ดูแลระบบ</p>
</div>`, staffName)
}
