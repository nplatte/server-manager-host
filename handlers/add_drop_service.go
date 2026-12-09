package handlers

import (
	"fmt"
	"net/http"

	"github.com/nplatte/server-manager-host/caller"
	"github.com/nplatte/server-manager-host/stores"
)

/*

The Add Service Handler is the Handler that is responsible for adding a service that already exists on
the target machine to the list of manageable services by the webserver

*/

type AddDropServiceHandler struct {
	s stores.ServiceStore
	c caller.Caller
}

func NewAddDropServiceHandler(store stores.ServiceStore, caller caller.Caller) (handler *AddDropServiceHandler) {
	return &AddDropServiceHandler{s: store, c: caller}
}

func (h *AddDropServiceHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.GET(w, r)
	case http.MethodPost:
		h.POST(w, r)
	default:
		w.WriteHeader(http.StatusForbidden)
	}
}

func (h *AddDropServiceHandler) GET(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
}

func (h *AddDropServiceHandler) POST(w http.ResponseWriter, r *http.Request) {
	serviceName := r.FormValue("name")
	for _, field := range []string{serviceName} {
		if field == "" {
			w.WriteHeader(http.StatusUnprocessableEntity)
			return
		}
	}
	fmt.Println(r.URL.Path)
	switch r.URL.Path {
	case "/add/service":
		_, err := h.c.AddService(serviceName)
		if err != nil {
			w.WriteHeader(http.StatusOK)
			return
		}

		w.WriteHeader(http.StatusSeeOther)
		h.s.AddService(serviceName)

		http.Redirect(w, r, "/home", http.StatusSeeOther)
	case "/drop/service":
		_, err := h.c.AddService(serviceName)
		if err != nil {
			w.WriteHeader(http.StatusOK)
			return
		}

		w.WriteHeader(http.StatusSeeOther)
		h.s.DropService(serviceName)

		http.Redirect(w, r, "/home", http.StatusSeeOther)
	}

}
