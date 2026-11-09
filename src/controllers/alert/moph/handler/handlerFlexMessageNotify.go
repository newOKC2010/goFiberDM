package handlerMophAlert

import (
	"fmt"

	mophAlertUtils "dm_backend/src/controllers/alert/moph/utils"
)

// แจ้ง admin เมื่อมีเจ้าหน้าที่ลงทะเบียนใหม่
func CreateStaffRegisterFlexMessage(staffName, facilityName, role string) mophAlertUtils.FlexMessage {
	roleLabel := "เจ้าหน้าที่ชุมชน"
	if role == "hospital" {
		roleLabel = "เจ้าหน้าที่โรงพยาบาล"
	}
	return mophAlertUtils.FlexMessage{
		Type:    "flex",
		AltText: "มีเจ้าหน้าที่ลงทะเบียนใหม่",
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
						Text:   "📋 มีเจ้าหน้าที่ลงทะเบียนใหม่",
						Weight: "bold",
						Size:   "sm",
						Color:  "#1d4ed8",
						Wrap:   true,
					},
					mophAlertUtils.FlexText{
						Type:  "text",
						Text:  fmt.Sprintf("ชื่อ: %s", staffName),
						Size:  "sm",
						Color: "#333333",
					},
					mophAlertUtils.FlexText{
						Type:  "text",
						Text:  fmt.Sprintf("สถานพยาบาล: %s", facilityName),
						Size:  "sm",
						Color: "#333333",
						Wrap:  true,
					},
					mophAlertUtils.FlexText{
						Type:  "text",
						Text:  fmt.Sprintf("ประเภท: %s", roleLabel),
						Size:  "sm",
						Color: "#333333",
					},
					mophAlertUtils.FlexText{
						Type:   "text",
						Text:   "กรุณาเข้าสู่ระบบเพื่ออนุมัติบัญชี",
						Size:   "xs",
						Color:  "#888888",
						Margin: "md",
						Wrap:   true,
					},
				},
			},
		},
	}
}

// แจ้ง hospital+admin เมื่อค่าผิดปกติ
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
						Text:  fmt.Sprintf("ผู้ป่วย CID: %s", patientCID),
						Size:  "sm",
						Color: "#333333",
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
					},
					mophAlertUtils.FlexText{
						Type:  "text",
						Text:  fmt.Sprintf("เวลา: %s", recordedAt),
						Size:  "sm",
						Color: "#333333",
					},
					mophAlertUtils.FlexText{
						Type:   "text",
						Text:   fmt.Sprintf("บันทึกโดย: %s", recorderName),
						Size:   "xs",
						Color:  "#888888",
						Margin: "sm",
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
