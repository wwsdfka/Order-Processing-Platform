package handler

import (
	"net/http"

	"github.com/go-chi/render"
	"github.com/wwsdfka/OrderProcessingPlatform/internal/repository"
)

type OrderHandler struct {
	repo *repository.OrderRepository
}

func New(repo *repository.OrderRepository) *OrderHandler {
	return &OrderHandler{repo: repo}
}

func (h *OrderHandler) Create(w http.ResponseWriter, r *http.Request) {
	var order repository.Order
	if err := render.DecodeJSON(r.Body, &order); err != nil {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, map[string]string{"error": "invalid request"})
		return
	}

	if err := h.repo.Create(r.Context(), &order); err != nil {
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, map[string]string{"error": "failed to create order"})
		return
	}

	render.Status(r, http.StatusCreated)
	render.JSON(w, r, order)
}
