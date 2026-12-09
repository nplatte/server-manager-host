package handlers

import (
	"net/http"

	"github.com/nplatte/server-manager-host/caller"
	"github.com/nplatte/server-manager-host/stores"
)

/*

The Drop Service Handler is the Handler that is responsible for dropping a service
that exists on the target machine. It does not delete the service, just stop and unlist

*/

type DropServiceHandler struct {
	s stores.ServiceStore
	c caller.Caller
}

func NewDropServiceHandler(store stores.ServiceStore, caller caller.Caller) (handler *DropServiceHandler) {
	return &DropServiceHandler{s: store, c: caller}
}

func (h *DropServiceHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.GET(w, r)
	case http.MethodPost:
		h.POST(w, r)
	default:
		w.WriteHeader(http.StatusForbidden)
	}
}

func (h *DropServiceHandler) GET(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
}

func (h *DropServiceHandler) POST(w http.ResponseWriter, r *http.Request) {
	serviceName := r.FormValue("name")

	for _, field := range []string{serviceName} {
		if field == "" {
			w.WriteHeader(http.StatusUnprocessableEntity)
			return
		}
	}

	_, err := h.c.AddService(serviceName)
	if err != nil {
		w.WriteHeader(http.StatusOK)
		return
	}

	w.WriteHeader(http.StatusSeeOther)
	h.s.DropService(serviceName)

	http.Redirect(w, r, "/home", http.StatusSeeOther)
}
