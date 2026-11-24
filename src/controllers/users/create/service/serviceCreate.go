package usersCreateService

import (
	regService "dm_backend/src/controllers/auth/register/service"
	regUtils "dm_backend/src/controllers/auth/register/utils"
	utils "dm_backend/src/controllers/users/create/utils"
)

// ใช้ query เดียวกับ register
var (
	EmailExists = regService.EmailExists
	FindByCID   = regService.FindByCID
)

// staff ลงให้ → role='patient' เสมอ, is_active=true (ไม่ต้องรออนุมัติ)
func toRegisterRequest(req utils.CreateRequest) regUtils.RegisterRequest {
	return regUtils.RegisterRequest{
		CID:       req.CID,
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Gender:    req.Gender,
		BirthDate: req.BirthDate,
		Phone:     req.Phone,
		Email:     req.Email,
		Role:      "patient",
	}
}

func CreatePatient(req utils.CreateRequest) error {
	return regService.CreateUser(toRegisterRequest(req), true)
}
