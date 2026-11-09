package handlerEmailAlert

import "fmt"

// แจ้ง admin เมื่อมีเจ้าหน้าที่ลงทะเบียนใหม่
func CreateStaffRegisterEmailHTML(staffName, facilityName, role string) string {
	roleLabel := "เจ้าหน้าที่ชุมชน"
	if role == "hospital" {
		roleLabel = "เจ้าหน้าที่โรงพยาบาล"
	}
	return fmt.Sprintf(`
<div style="font-family:sans-serif;max-width:480px;margin:auto;padding:24px;border:1px solid #e5e7eb;border-radius:8px">
  <h2 style="color:#1d4ed8;margin:0 0 16px">แจ้งเตือน: มีเจ้าหน้าที่ลงทะเบียนใหม่</h2>
  <p><b>ชื่อ:</b> %s</p>
  <p><b>สถานพยาบาล:</b> %s</p>
  <p><b>ประเภท:</b> %s</p>
  <p style="color:#6b7280;font-size:13px">กรุณาเข้าสู่ระบบเพื่ออนุมัติบัญชีดังกล่าว</p>
</div>`, staffName, facilityName, roleLabel)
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
