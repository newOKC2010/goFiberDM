package dashboardUtils

type QueryFilter struct {
	DateFrom string `query:"date_from"`
	DateTo   string `query:"date_to"`
	TimeFrom string `query:"time_from"`
	TimeTo   string `query:"time_to"`
}

// Summary
type RecorderTypeStat struct {
	RecorderType string `json:"recorder_type"`
	Count        int    `json:"count"`
}

type SummaryStat struct {
	TotalRecords   int                `json:"total_records"`
	UniquePatients int                `json:"unique_patients"`
	ByRecorderType []RecorderTypeStat `json:"by_recorder_type"`
}

// Blood Sugar
type BloodSugarByMeal struct {
	MealTiming string   `json:"meal_timing"`
	Avg        *float64 `json:"avg"`
	Max        *float64 `json:"max"`
	Min        *float64 `json:"min"`
}

type BloodSugarRange struct {
	Low    int `json:"low"`    // < 70
	Normal int `json:"normal"` // 70–200
	High   int `json:"high"`   // > 200
}

type BloodSugarStat struct {
	Avg     *float64           `json:"avg"`
	Max     *float64           `json:"max"`
	Min     *float64           `json:"min"`
	ByMeal  []BloodSugarByMeal `json:"by_meal"`
	Range   BloodSugarRange    `json:"range"`
}

// Blood Pressure
type BPStat struct {
	AvgSystolic  *float64 `json:"avg_systolic"`
	AvgDiastolic *float64 `json:"avg_diastolic"`
	Hypertension int      `json:"hypertension"` // systolic>=140 or diastolic>=90
	Normal       int      `json:"normal"`
}

// Trend (per day)
type TrendItem struct {
	Date          string   `json:"date"`
	RecordCount   int      `json:"record_count"`
	AvgBloodSugar *float64 `json:"avg_blood_sugar"`
}

// Response
type DashboardResponse struct {
	Success    bool           `json:"success"`
	Message    string         `json:"message"`
	Summary    SummaryStat    `json:"summary"`
	BloodSugar BloodSugarStat `json:"blood_sugar"`
	BP         BPStat         `json:"blood_pressure"`
	Trend      []TrendItem    `json:"trend"`
}
