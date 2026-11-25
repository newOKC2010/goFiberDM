package staffViewHandler

import (
	"strings"

	regHandler "dm_backend/src/controllers/auth/register/handler"
	patientViewHandler "dm_backend/src/controllers/record/patient/view/handler"
	patientViewUtils "dm_backend/src/controllers/record/patient/view/utils"
)

// ParseFilters — filter เดียวกับ patient view + cid (optional) + name
func ParseFilters(cid, name, dateFrom, dateTo, timeFrom, timeTo, mealTiming string) (patientViewUtils.Filter, string) {
	f, msg := patientViewHandler.ParseFilters(dateFrom, dateTo, timeFrom, timeTo, mealTiming)
	if msg != "" {
		return f, msg
	}
	cid = strings.TrimSpace(cid)
	if cid != "" {
		if m := regHandler.ValidateCID(cid); m != "" {
			return f, m
		}
		f.CID = cid
	}
	f.Name = strings.TrimSpace(name)
	return f, ""
}
