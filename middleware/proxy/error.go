package proxy

type errorResponseBody struct {
	Errors []errorInfo `json:"errors"`
	_      struct{}
}

type errorInfo struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}
