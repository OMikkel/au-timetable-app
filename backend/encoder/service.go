package encoder

type Service struct {
	Name    string
	Methods []Method
}

type Method struct {
	Name       string
	Parameters []string
}
