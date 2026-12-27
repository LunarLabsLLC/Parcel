package fault

import "net/http"

type Fault struct {
	Status  int
	Code    string
	Message string
	Region  string
}

func (f *Fault) Error() string {
	return f.Code + ": " + f.Message
}

func New(status int, code, message string) *Fault {
	return &Fault{Status: status, Code: code, Message: message}
}

func Denied(message string) *Fault {
	return New(http.StatusForbidden, "AccessDenied", message)
}

func Invalid(message string) *Fault {
	return New(http.StatusBadRequest, "InvalidArgument", message)
}

func BadRequest(message string) *Fault {
	return New(http.StatusBadRequest, "InvalidRequest", message)
}

func NotImplemented(message string) *Fault {
	return New(http.StatusNotImplemented, "NotImplemented", message)
}
