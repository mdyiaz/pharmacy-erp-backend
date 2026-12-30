package layers

import "net/http"

type Controller interface {
	Handle(w http.ResponseWriter, r *http.Request)
}

type BaseController struct{}

func (c *BaseController) Handle(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "not implemented", http.StatusNotImplemented)
}
