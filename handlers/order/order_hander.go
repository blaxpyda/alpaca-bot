package order

import (
	"encoding/json"
	"net/http"

	"github.com/alpacahq/alpaca-trade-api-go/v3/alpaca"
	"github.com/gorilla/mux"
	"thugcorp.io/alpaca/logger"
	repository "thugcorp.io/alpaca/repository/order"
)

type orderHandler struct {
	orderRepo repository.OrderRepository
	logger    *logger.Logger
}

func NewOrderHandler(orderRepo repository.OrderRepository, logger *logger.Logger) *orderHandler {
	return &orderHandler{
		orderRepo: orderRepo,
		logger:    logger,
	}
}

func (oh *orderHandler) CloseAllPositions(w http.ResponseWriter, r *http.Request) {
	var req alpaca.CloseAllPositionsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		oh.logger.Error("Error decoding request body", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	
	orders, err := oh.orderRepo.CloseAllPositions(req)
	if err != nil {
		oh.logger.Error("Error closing all positions", err)
		http.Error(w, "Failed to close all positions", http.StatusInternalServerError)
		return
	}
	oh.logger.Info("All positions closed successfully")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(orders)
}

func (oh *orderHandler) ClosePosition(w http.ResponseWriter, r *http.Request) {
	var req alpaca.ClosePositionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		oh.logger.Error("Error decoding request body", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	order, err := oh.orderRepo.ClosePosition("", req)
	if err != nil {
		oh.logger.Error("Error closing position", err)
		http.Error(w, "Failed to close position", http.StatusInternalServerError)
		return
	}
	oh.logger.Info("Position closed successfully")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(order)
}

func (oh *orderHandler) GetOrder(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]
	if id == "" {
		http.Error(w, "Missing required parameter 'id'", http.StatusBadRequest)
		return
	}
	var req alpaca.GetOrdersRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		oh.logger.Error("Error decoding request body", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	order, err := oh.orderRepo.GetOrder(id)
	if err != nil {
		oh.logger.Error("Error retrieving order", err)
		http.Error(w, "Failed to retrieve order", http.StatusInternalServerError)
		return
	}
	oh.logger.Info("Order retrieved successfully")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(order)
}

func (oh *orderHandler) GetOrderByClientOrderID(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	client_order_id := vars["client_order_id"]
	if client_order_id == "" {
		http.Error(w, "Missing required parameter 'client_order_id'", http.StatusBadRequest)
		return
	}
	order, err := oh.orderRepo.GetOrderByClientOrderID(client_order_id)
	if err != nil {
		oh.logger.Error("Error retrieving order by client order ID", err)
		http.Error(w, "Failed to retrieve order", http.StatusInternalServerError)
		return
	}
	oh.logger.Info("Order retrieved successfully")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(order)
}

func (oh *orderHandler) GetOrders(w http.ResponseWriter, r *http.Request) {
	var req alpaca.GetOrdersRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		oh.logger.Error("Error decoding request body", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	orders, err := oh.orderRepo.GetOrders(req)
	if err != nil {
		oh.logger.Error("Error retrieving orders", err)
		http.Error(w, "Failed to retrieve orders", http.StatusInternalServerError)
		return
	}
	oh.logger.Info("Orders retrieved successfully")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(orders)
}

func (oh *orderHandler) PlaceOrder(w http.ResponseWriter, r *http.Request) {
	var req alpaca.PlaceOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		oh.logger.Error("Error decoding request body", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	order, err := oh.orderRepo.PlaceOrder(req)
	if err != nil {
		oh.logger.Error("Error placing order", err)
		http.Error(w, "Failed to place order", http.StatusInternalServerError)
		return
	}
	oh.logger.Info("Order placed successfully")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(order)
}

func (oh *orderHandler) ReplaceOrder(w http.ResponseWriter, r *http.Request) {
	var req alpaca.ReplaceOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		oh.logger.Error("Error decoding request body", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	order, err := oh.orderRepo.ReplaceOrder("", req)
	if err != nil {
		oh.logger.Error("Error replacing order", err)
		http.Error(w, "Failed to replace order", http.StatusInternalServerError)
		return
	}
	oh.logger.Info("Order replaced successfully")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(order)
}

func (oh *orderHandler) RegisterRoutes(mux *mux.Router) {
	mux.HandleFunc("/orders/close_all", oh.CloseAllPositions).Methods(http.MethodPost)
	mux.HandleFunc("/orders/close", oh.ClosePosition).Methods(http.MethodPost)
	mux.HandleFunc("/order", oh.GetOrder).Methods(http.MethodGet)
	mux.HandleFunc("/order/by_client_order_id", oh.GetOrderByClientOrderID).Methods(http.MethodGet)
	mux.HandleFunc("/orders", oh.GetOrders).Methods(http.MethodGet)
	mux.HandleFunc("/order/place", oh.PlaceOrder).Methods(http.MethodPost)
	mux.HandleFunc("/order/replace", oh.ReplaceOrder).Methods(http.MethodPost)
}
