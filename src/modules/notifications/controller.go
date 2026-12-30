package notifications

import "net/http"

type Controller struct{}

func (c *Controller) Handle(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "not implemented", http.StatusNotImplemented)
}
