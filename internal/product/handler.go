package product

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/LAGGOUNE-Walid/go-observability-api/internal/utils"
	"github.com/go-chi/chi/v5"
)

type Handler struct {
	repo Repository
}

func NewHandler(repo Repository) *Handler {
	return &Handler{repo: repo}
}

func (h *Handler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Get("/", h.listProducts)
	r.Post("/", h.createProduct)
	r.Get("/{id}", h.getProduct)
	r.Patch("/{id}", h.updateProduct)
	r.Delete("/{id}", h.deleteProduct)
	return r
}

func (h *Handler) listProducts(w http.ResponseWriter, r *http.Request) {
	products, err := h.repo.GetAll(r.Context())
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "failed to get products")
		return
	}
	if products == nil {
		products = []Product{}
	}
	utils.WriteJson(w, http.StatusOK, products)
}

func (h *Handler) createProduct(w http.ResponseWriter, r *http.Request) {
	var req CreateProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Name == "" {
		utils.WriteError(w, http.StatusBadRequest, "name field is required")
		return
	}
	product, err := h.repo.Create(r.Context(), req)
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "failed to create product")
		return
	}
	utils.WriteJson(w, http.StatusCreated, product)
}

func (h *Handler) getProduct(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	product, err := h.repo.GetByID(r.Context(), id)
	if err == sql.ErrNoRows {
		utils.WriteError(w, http.StatusNotFound, "product not found")
		return
	}
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "failed to get product")
		return
	}
	utils.WriteJson(w, http.StatusOK, product)
}

func (h *Handler) updateProduct(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	var req UpdateProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	product, err := h.repo.Update(r.Context(), id, req)
	if err == sql.ErrNoRows {
		utils.WriteError(w, http.StatusNotFound, "product not found")
		return
	}
	if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "failed to update product")
		return
	}
	utils.WriteJson(w, http.StatusOK, product)
}

func (h *Handler) deleteProduct(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		utils.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.repo.Delete(r.Context(), id); err == sql.ErrNoRows {
		utils.WriteError(w, http.StatusNotFound, "product not found")
		return
	} else if err != nil {
		utils.WriteError(w, http.StatusInternalServerError, "failed to delete product")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
