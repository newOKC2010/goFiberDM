package loadEnv

import (
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

func init() {
	godotenv.Load()
}

func LoadPort() string {
	return os.Getenv("PORT")
}

func LoadDBUrl() string {
	return os.Getenv("DB_URL_DM")
}

func LoadCreateModel() string {
	return os.Getenv("CREATE_MODEL_DM")
}

func LoadJWT() JWT {
	return JWT{
		Secret:   os.Getenv("JWT_SECRET"),
		ExpireIn: os.Getenv("JWT_EXPIRES_IN"),
	}
}

func LoadOTPExpiresIn() string {
	return os.Getenv("OTP_EXPIRES_IN")
}

func LoadEmail() EmailConfig {
	return EmailConfig{
		Email:    os.Getenv("EMAIL"),
		Password: os.Getenv("EMAIL_PASSWORD"),
	}
}

func LoadMOPHAlert() MOPHAlertConfig {
	return MOPHAlertConfig{
		URL:       os.Getenv("MOPH_ALERT_URL"),
		Method:    os.Getenv("MOPH_ALERT_METHOD"),
		ClientID:  os.Getenv("MOPH_ALERT_CLIENT_ID"),
		SecretKey: os.Getenv("MOPH_ALERT_SECRET_KEY"),
	}
}

func envInt(key string, def int) int {
	if v, err := strconv.Atoi(os.Getenv(key)); err == nil {
		return v
	}
	return def
}

// LoadThreshold — เกณฑ์ค่าผิดปกติ (ไม่ set จะใช้ค่า default)
func LoadThreshold() Threshold {
	return Threshold{
		SugarLow:      envInt("THRESHOLD_SUGAR_LOW", 70),
		SugarHigh:     envInt("THRESHOLD_SUGAR_HIGH", 200),
		SystolicHigh:  envInt("THRESHOLD_SYSTOLIC", 140),
		DiastolicHigh: envInt("THRESHOLD_DIASTOLIC", 90),
	}
}

func LoadCORS() CORS {
	credentials, _ := strconv.ParseBool(os.Getenv("CORS_CREDENTIALS"))
	return CORS{
		Origins:     strings.Split(os.Getenv("CORS_ORIGINS"), ","),
		Credentials: credentials,
		Methods:     strings.Split(os.Getenv("CORS_METHODS"), ","),
		Headers:     strings.Split(os.Getenv("CORS_HEADERS"), ","),
	}
}
