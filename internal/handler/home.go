package handler

import (
	"fmt"
	"net/http"
)

type DefaultHandler struct {}

func (h *DefaultHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {

	w.Header().Add("Content-Type", "text/plain")
	w.WriteHeader(http.StatusOK)

	fmt.Fprintf(w, "yes i'm alive right now.\n")

}
