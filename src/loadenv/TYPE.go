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
