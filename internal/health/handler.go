package health

import (
	"database/sql"
	"net/http"

	"github.com/LAGGOUNE-Walid/go-observability-api/internal/utils"
)

type Handler struct {
	db *sql.DB
}

func NewHandler(db *sql.DB) *Handler {
	return &Handler{db: db}
}

func (h *Handler) Live(w http.ResponseWriter, r *http.Request) {
	utils.WriteJson(w, http.StatusOK, []byte(`{"status" : "ok"}`))
}

func (h *Handler) Ready(w http.ResponseWriter, r *http.Request) {
	err := h.db.PingContext(r.Context())
	if err != nil {
		utils.WriteJson(w, http.StatusServiceUnavailable, []byte(`{"status" : "not ready"}`))
		return
	}
	utils.WriteJson(w, http.StatusOK, []byte(`{"status" : "ready"}`))
}
