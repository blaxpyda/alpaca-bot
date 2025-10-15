package repository

import (
	"encoding/json"
	"net/http"
	"os"
	"strings"

	"thugcorp.io/alpaca/logger"
	"thugcorp.io/alpaca/models"
)

type OrderRepository interface {
	// Define methods for order repository
	CreateOrder(order models.Order) (models.Order, error)
	GetAllOrders(order models.AllOrdersResponse) (models.OrdersResponse, error)
	DeleteAllOrders(order models.Order) error
	GetOrderByClientId(clientOrderId string) (models.Order, error)
	GetOrderById(id string) (models.Order, error)
	ReplaceOrderById(id string, newOrder models.Order) error
	DeleteOrderById(id string) error
}

type orderRepo struct {
	// Define fields for order repository
	*logger.Logger
}

var (
	baseUrl = "https://paper-api.alpaca.markets"
	apiKey = os.Getenv("ALPACA_API_KEY")
	apiSecret = os.Getenv("ALPACA_SECRET_KEY")
)

func NewOrderRepo(logger *logger.Logger) OrderRepository {
	return &orderRepo{
		Logger: logger,
	}
}

func (r *orderRepo) CreateOrder(order models.Order) (models.Order, error) {
	url := baseUrl + "/v2/orders"
	payload := strings.NewReader("{\"type\":\"market\",\"time_in_force\":\"day\"}")
	req, _ := http.NewRequest("POST", url, payload)
	req.Header.Add("accept", "application/json")
	req.Header.Add("content-type", "application/json")
	req.Header.Add("APCA-API-KEY-ID", apiKey)
	req.Header.Add("APCA-API-SECRET-KEY", apiSecret)

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		r.Error("Failed to create order:", err)
		return models.Order{}, err
	}
	defer res.Body.Close()


	return models.Order{}, nil
}

func (r *orderRepo) GetAllOrders(order models.AllOrdersResponse) (models.OrdersResponse, error) {

	url := baseUrl + "/v2/orders"
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		r.Error("Failed to create request:", err)
		return models.OrdersResponse{}, err
	}
	req.Header.Add("accept", "application/json")
	req.Header.Add("content-type", "application/json")
	req.Header.Add("APCA-API-KEY-ID", apiKey)
	req.Header.Add("APCA-API-SECRET-KEY", apiSecret)

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		r.Error("Failed to fetch orders:", err)
		r.Logger.Error("Failed to fetch orders:", err)
		return models.OrdersResponse{}, err
	}
	defer res.Body.Close()

	var allOrders models.OrdersResponse

	if decodeErr := json.NewDecoder(res.Body).Decode(&allOrders); decodeErr != nil {
		r.Error("Failed to decode orders:", decodeErr)
		return models.OrdersResponse{}, decodeErr
	}

	return allOrders, nil
}

func (r *orderRepo) DeleteAllOrders(order models.Order) error {
	url := baseUrl + "/v2/orders"
	req, _ := http.NewRequest("DELETE", url, nil)
	req.Header.Add("accept", "application/json")
	req.Header.Add("content-type", "application/json")
	req.Header.Add("APCA-API-KEY-ID", apiKey)
	req.Header.Add("APCA-API-SECRET-KEY", apiSecret)

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		r.Error("Failed to delete orders:", err)
		return err
	}
	defer res.Body.Close()

	return nil
}

func (r *orderRepo) GetOrderByClientId(clientOrderId string) (models.Order, error) {
	// Implement the logic to get an order by client order ID
	return models.Order{}, nil
}

func (r *orderRepo) GetOrderById(id string) (models.Order, error) {
	url := baseUrl + "/v2/orders/" + id
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Add("accept", "application/json")
	req.Header.Add("content-type", "application/json")
	req.Header.Add("APCA-API-KEY-ID", apiKey)
	req.Header.Add("APCA-API-SECRET-KEY", apiSecret)

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		r.Error("Failed to fetch order by ID:", err)
		r.Logger.Error("Failed to fetch order by ID:", err)
		return models.Order{}, err
	}
	defer res.Body.Close()

	var order models.Order
	
	if decodeErr := json.NewDecoder(res.Body).Decode(&order); decodeErr != nil {
		r.Error("Failed to decode order:", decodeErr)
		return models.Order{}, decodeErr
	}

	return order, nil
}

func (r *orderRepo) ReplaceOrderById(id string, newOrder models.Order) error {
	// Implement the logic to replace an order by ID
	return nil
}

func (r *orderRepo) DeleteOrderById(id string) error {
	url := baseUrl + "/v2/orders/" + id
	req, _ := http.NewRequest("DELETE", url, nil)

	req.Header.Add("accept", "application/json")
	req.Header.Add("content-type", "application/json")
	req.Header.Add("APCA-API-KEY-ID", apiKey)
	req.Header.Add("APCA-API-SECRET-KEY", apiSecret)

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		r.Error("Failed to delete order by ID:", err)
		return err
	}
	defer res.Body.Close()

	return nil
}


