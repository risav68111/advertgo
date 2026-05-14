package handler

import "net/http"

type UserHandler struct{}

func NewUserHandler() *UserHandler {
	return &UserHandler{}
}

func (h *UserHandler) GetAllUser(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}


	w.Header().Add("Content-Type", "application/json") // application/json, text/plain, text/html
	w.WriteHeader(http.StatusOK)

	w.Write([]byte(`[{"id": "1", "name": "risav"}, {"id": "2", "name": "risav kr"}, {"id": "3", "name": "rishav kr"}, {"id": "4", "name": "rishav"}]`))
}

// func (h &UserHandler) ServerHTTP(w http.ResponseWriter, r *http.Request) {
// 	fmt.Println("r ", r)
// }
