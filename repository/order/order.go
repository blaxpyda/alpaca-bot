package order

import (
	"github.com/alpacahq/alpaca-trade-api-go/v3/alpaca"
	"thugcorp.io/alpaca/logger"
)

type orderRepository struct {
	client *alpaca.Client
	logger *logger.Logger
}

type OrderRepository interface {
	CloseAllPositions(req alpaca.CloseAllPositionsRequest) ([]alpaca.Order, error)
	ClosePosition(symbol string, req alpaca.ClosePositionRequest) (*alpaca.Order, error)
	GetOrder(orderID string) (*alpaca.Order, error)
	GetOrderByClientOrderID(clientOrderID string) (*alpaca.Order, error)
	GetOrders(req alpaca.GetOrdersRequest) ([]alpaca.Order, error)
	PlaceOrder(req alpaca.PlaceOrderRequest) (*alpaca.Order, error)
	ReplaceOrder(orderID string, req alpaca.ReplaceOrderRequest) (*alpaca.Order, error)
}

func NewOrderRepository(client *alpaca.Client, logger *logger.Logger) *orderRepository {
	return &orderRepository{
		client: client,
		logger: logger,
	}
}

func (or *orderRepository) CloseAllPositions(req alpaca.CloseAllPositionsRequest) ([]alpaca.Order, error) {
	orders, err := or.client.CloseAllPositions(alpaca.CloseAllPositionsRequest(req))
	if err != nil {
		or.logger.Error("Failed to close all positions", err)
		return nil, err
	}
	or.logger.Info("Successfully closed all positions")
	return orders, nil
}

func (or *orderRepository) ClosePosition(symbol string, req alpaca.ClosePositionRequest) (*alpaca.Order, error) {
	order, err := or.client.ClosePosition(symbol, alpaca.ClosePositionRequest(req))
	if err != nil {
		or.logger.Error("Failed to close position for symbol: "+symbol, err)
		return nil, err
	}
	or.logger.Info("Successfully closed position for symbol: " + symbol)
	return order, nil
}

func (or *orderRepository) GetOrder(orderID string) (*alpaca.Order, error) {
	order, err := or.client.GetOrder(orderID)
	if err != nil {
		or.logger.Error("Failed to get order with ID: "+orderID, err)
		return nil, err
	}
	or.logger.Info("Successfully retrieved order with ID: " + orderID)
	return order, nil
}

func (or *orderRepository) GetOrderByClientOrderID(clientOrderID string) (*alpaca.Order, error) {
	order, err := or.client.GetOrderByClientOrderID(clientOrderID)
	if err != nil {
		or.logger.Error("Failed to get order with Client Order ID: "+clientOrderID, err)
		return nil, err
	}
	or.logger.Info("Successfully retrieved order with Client Order ID: " + clientOrderID)
	return order, nil
}

func (or *orderRepository) GetOrders(req alpaca.GetOrdersRequest) ([]alpaca.Order, error) {
	orders, err := or.client.GetOrders(alpaca.GetOrdersRequest(req))
	if err != nil {
		or.logger.Error("Failed to get orders", err)
		return nil, err
	}
	or.logger.Info("Successfully retrieved orders")
	return orders, nil
}

func (or *orderRepository) PlaceOrder(req alpaca.PlaceOrderRequest) (*alpaca.Order, error) {
	sdkReq := alpaca.PlaceOrderRequest(req)
	order, err := or.client.PlaceOrder(sdkReq)
	if err != nil {
		or.logger.Error("Failed to place order", err)
		return nil, err
	}
	or.logger.Info("Successfully placed order")
	return order, nil
}

func (or *orderRepository) ReplaceOrder(orderID string, req alpaca.ReplaceOrderRequest) (*alpaca.Order, error) {
	order, err := or.client.ReplaceOrder(orderID, req)
	if err != nil {
		or.logger.Error("Failed to replace order with ID: "+orderID, err)
		return nil, err
	}
	or.logger.Info("Successfully replaced order with ID: " + orderID)
	return order, nil
}

