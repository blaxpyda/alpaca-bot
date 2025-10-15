package handlers

import (
	"net/http"

	"thugcorp.io/alpaca/logger"
	"thugcorp.io/alpaca/models"
	"thugcorp.io/alpaca/repository"
)

type OrderHandler struct {
	orderRepo repository.OrderRepository
	*logger.Logger
}

func NewOrderHandler(orderRepo repository.OrderRepository, logger *logger.Logger) *OrderHandler {
	return &OrderHandler{
		orderRepo: orderRepo,
		Logger:   logger,
	}
}

func (h *OrderHandler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	order, err := h.orderRepo.CreateOrder(models.Order{})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to create order", err)
		return
	}

	respondWithJSON(w, http.StatusOK, order)
}

func(h *OrderHandler) GetAllOrders(w http.ResponseWriter, r *http.Request) {
	orders, err := h.orderRepo.GetAllOrders(models.AllOrdersResponse{})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to fetch orders", err)
		return
	}
	respondWithJSON(w, http.StatusOK, orders)
}

func (h *OrderHandler) DeleteAllOrders(w http.ResponseWriter, r *http.Request) {
	err := h.orderRepo.DeleteAllOrders(models.Order{})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to delete orders", err)
		return
	}
	respondWithJSON(w, http.StatusOK, map[string]string{"message": "All orders deleted successfully"})
}

func (h *OrderHandler) GetOrderByClientId(w http.ResponseWriter, r *http.Request) {
	clientOrderId := r.URL.Query().Get("client_order_id")
	if clientOrderId == "" {
		respondWithError(w, http.StatusBadRequest, "client_order_id is required", nil)
		return
	}

	order, err := h.orderRepo.GetOrderByClientId(clientOrderId)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to fetch order", err)
		return
	}

	respondWithJSON(w, http.StatusOK, order)
}

func (h *OrderHandler) GetOrderById(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		respondWithError(w, http.StatusBadRequest, "id is required", nil)
		return
	}

	order, err := h.orderRepo.GetOrderById(id)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to fetch order", err)
		return
	}

	respondWithJSON(w, http.StatusOK, order)
}

func (h *OrderHandler) ReplaceOrderById(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		respondWithError(w, http.StatusBadRequest, "id is required", nil)
		return
	}

	err := h.orderRepo.ReplaceOrderById(id, models.Order{})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to replace order", err)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]string{"message": "Order replaced successfully"})
}

func (h *OrderHandler) DeleteOrderById(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		respondWithError(w, http.StatusBadRequest, "id is required", nil)
		return
	}

	err := h.orderRepo.DeleteOrderById(id)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to delete order", err)
		return
	}

	respondWithJSON(w, http.StatusOK, map[string]string{"message": "Order deleted successfully"})
}





