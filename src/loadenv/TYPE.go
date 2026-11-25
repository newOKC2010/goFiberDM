package loadEnv

type CORS struct {
	Origins     []string
	Credentials bool
	Methods     []string
	Headers     []string
}

type JWT struct {
	Secret   string
	ExpireIn string
}

type EmailConfig struct {
	Email    string
	Password string
}

type MOPHAlertConfig struct {
	URL       string
	Method    string
	ClientID  string
	SecretKey string
}

type Threshold struct {
	SugarLow      int // น้ำตาลต่ำกว่านี้ = ผิดปกติ
	SugarHigh     int // น้ำตาลสูงกว่านี้ = ผิดปกติ
	SystolicHigh  int // ความดันบนสูงถึงนี้ = ผิดปกติ
	DiastolicHigh int // ความดันล่างสูงถึงนี้ = ผิดปกติ
}
