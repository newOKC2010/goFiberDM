package usersCreateHandler

import regHandler "dm_backend/src/controllers/auth/register/handler"

// reuse validators จาก register ทั้งหมด (กฎเดียวกัน)
var (
	ValidateEmail     = regHandler.ValidateEmail
	ValidateGender    = regHandler.ValidateGender
	ValidateCID       = regHandler.ValidateCID
	ValidateBirthDate = regHandler.ValidateBirthDate
	ValidatePhone     = regHandler.ValidatePhone
	ToISODate         = regHandler.ToISODate
)
