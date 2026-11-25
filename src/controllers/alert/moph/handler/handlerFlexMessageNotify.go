package handlerMophAlert

import (
	"fmt"

	mophAlertUtils "dm_backend/src/controllers/alert/moph/utils"
)

// แจ้ง admin เมื่อมีผู้ใช้ลงทะเบียนใหม่
func CreateUserRegisterFlexMessage(fullName, role string) mophAlertUtils.FlexMessage {
	roleLabel := "ผู้ป่วย"
	note := "บัญชีใช้งานได้ทันที"
	noteColor := "#888888"
	if role == "staff" {
		roleLabel = "เจ้าหน้าที่"
		note = "กรุณาเข้าสู่ระบบเพื่ออนุมัติบัญชี"
		noteColor = "#dc2626"
	}
	return mophAlertUtils.FlexMessage{
		Type:    "flex",
		AltText: "มีผู้ใช้ลงทะเบียนใหม่",
		Contents: mophAlertUtils.FlexBubble{
			Type: "bubble",
			Header: &mophAlertUtils.FlexBox{
				Type:   "box",
				Layout: "vertical",
				Contents: []interface{}{
					mophAlertUtils.FlexText{
						Type:   "text",
						Text:   "🩺 ระบบติดตามเบาหวาน DM",
						Weight: "bold",
						Size:   "md",
						Color:  "#6ee778ff",
					},
				},
			},
			Body: &mophAlertUtils.FlexBox{
				Type:    "box",
				Layout:  "vertical",
				Spacing: "md",
				Contents: []interface{}{
					mophAlertUtils.FlexText{
						Type:   "text",
						Text:   "📋 มีผู้ใช้ลงทะเบียนใหม่",
						Weight: "bold",
						Size:   "sm",
						Color:  "#1d4ed8",
						Wrap:   true,
					},
					mophAlertUtils.FlexText{
						Type:  "text",
						Text:  fmt.Sprintf("ชื่อ: %s", fullName),
						Size:  "sm",
						Color: "#333333",
					},
					mophAlertUtils.FlexText{
						Type:  "text",
						Text:  fmt.Sprintf("ประเภท: %s", roleLabel),
						Size:  "sm",
						Color: "#333333",
					},
					mophAlertUtils.FlexText{
						Type:   "text",
						Text:   note,
						Size:   "xs",
						Color:  noteColor,
						Margin: "md",
						Wrap:   true,
					},
				},
			},
		},
	}
}

// แจ้ง staff+admin เมื่อค่าผิดปกติ
func CreateThresholdAlertFlexMessage(patientCID, alertType, value, recordedAt, recorderName string) mophAlertUtils.FlexMessage {
	return mophAlertUtils.FlexMessage{
		Type:    "flex",
		AltText: "⚠️ แจ้งเตือนค่าผิดปกติ",
		Contents: mophAlertUtils.FlexBubble{
			Type: "bubble",
			Header: &mophAlertUtils.FlexBox{
				Type:   "box",
				Layout: "vertical",
				Contents: []interface{}{
					mophAlertUtils.FlexText{
						Type:   "text",
						Text:   "🩺 ระบบติดตามเบาหวาน DM",
						Weight: "bold",
						Size:   "md",
						Color:  "#6ee778ff",
					},
				},
			},
			Body: &mophAlertUtils.FlexBox{
				Type:    "box",
				Layout:  "vertical",
				Spacing: "md",
				Contents: []interface{}{
					mophAlertUtils.FlexText{
						Type:   "text",
						Text:   "⚠️ ตรวจพบค่าผิดปกติ",
						Weight: "bold",
						Size:   "sm",
						Color:  "#dc2626",
						Wrap:   true,
					},
					mophAlertUtils.FlexText{
						Type:  "text",
						Text:  fmt.Sprintf("ผู้ป่วย: %s", patientCID),
						Size:  "sm",
						Color: "#333333",
						Wrap:  true,
					},
					mophAlertUtils.FlexText{
						Type:  "text",
						Text:  fmt.Sprintf("ประเภท: %s", alertType),
						Size:  "sm",
						Color: "#333333",
						Wrap:  true,
					},
					mophAlertUtils.FlexText{
						Type:  "text",
						Text:  fmt.Sprintf("ค่าที่ตรวจพบ: %s", value),
						Size:  "sm",
						Color: "#333333",
						Wrap:  true,
					},
					mophAlertUtils.FlexText{
						Type:  "text",
						Text:  fmt.Sprintf("วันที่/เวลา: %s", recordedAt),
						Size:  "sm",
						Color: "#333333",
						Wrap:  true,
					},
					mophAlertUtils.FlexText{
						Type:   "text",
						Text:   fmt.Sprintf("บันทึกโดย: %s", recorderName),
						Size:   "xs",
						Color:  "#888888",
						Margin: "sm",
						Wrap:   true,
					},
				},
			},
		},
	}
}

// แจ้ง staff เมื่อได้รับอนุมัติ
func CreateStaffApprovedFlexMessage(staffName string) mophAlertUtils.FlexMessage {
	return mophAlertUtils.FlexMessage{
		Type:    "flex",
		AltText: "บัญชีของคุณได้รับการอนุมัติแล้ว",
		Contents: mophAlertUtils.FlexBubble{
			Type: "bubble",
			Header: &mophAlertUtils.FlexBox{
				Type:   "box",
				Layout: "vertical",
				Contents: []interface{}{
					mophAlertUtils.FlexText{
						Type:   "text",
						Text:   "🩺 ระบบติดตามเบาหวาน DM",
						Weight: "bold",
						Size:   "md",
						Color:  "#6ee778ff",
					},
				},
			},
			Body: &mophAlertUtils.FlexBox{
				Type:    "box",
				Layout:  "vertical",
				Spacing: "md",
				Contents: []interface{}{
					mophAlertUtils.FlexText{
						Type:   "text",
						Text:   "✅ บัญชีได้รับการอนุมัติแล้ว",
						Weight: "bold",
						Size:   "sm",
						Color:  "#16a34a",
					},
					mophAlertUtils.FlexText{
						Type:  "text",
						Text:  fmt.Sprintf("เรียน คุณ%s", staffName),
						Size:  "sm",
						Color: "#333333",
					},
					mophAlertUtils.FlexText{
						Type:   "text",
						Text:   "สามารถเข้าสู่ระบบได้ทันที",
						Size:   "sm",
						Color:  "#555555",
						Margin: "sm",
					},
				},
			},
		},
	}
}

// แจ้งผู้ใช้เมื่อถูกระงับบัญชี
func CreateStaffSuspendedFlexMessage(staffName string) mophAlertUtils.FlexMessage {
	return mophAlertUtils.FlexMessage{
		Type:    "flex",
		AltText: "บัญชีของคุณถูกระงับการใช้งาน",
		Contents: mophAlertUtils.FlexBubble{
			Type: "bubble",
			Header: &mophAlertUtils.FlexBox{
				Type:   "box",
				Layout: "vertical",
				Contents: []interface{}{
					mophAlertUtils.FlexText{
						Type:   "text",
						Text:   "🩺 ระบบติดตามเบาหวาน DM",
						Weight: "bold",
						Size:   "md",
						Color:  "#6ee778ff",
					},
				},
			},
			Body: &mophAlertUtils.FlexBox{
				Type:    "box",
				Layout:  "vertical",
				Spacing: "md",
				Contents: []interface{}{
					mophAlertUtils.FlexText{
						Type:   "text",
						Text:   "⛔ บัญชีถูกระงับการใช้งาน",
						Weight: "bold",
						Size:   "sm",
						Color:  "#dc2626",
					},
					mophAlertUtils.FlexText{
						Type:  "text",
						Text:  fmt.Sprintf("เรียน คุณ%s", staffName),
						Size:  "sm",
						Color: "#333333",
						Wrap:  true,
					},
					mophAlertUtils.FlexText{
						Type:   "text",
						Text:   "หากมีข้อสงสัยกรุณาติดต่อผู้ดูแลระบบ",
						Size:   "sm",
						Color:  "#555555",
						Margin: "sm",
						Wrap:   true,
					},
				},
			},
		},
	}
}
