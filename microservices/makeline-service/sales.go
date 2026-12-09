package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/Azure/azure-sdk-for-go/sdk/messaging/azeventhubs"
)

// SalesEvent is one purchased line item from a completed order.
type SalesEvent struct {
	OrderID   string  `json:"orderId"`
	ProductID int     `json:"productId"`
	Quantity  int     `json:"quantity"`
	Price     float64 `json:"price"`
	Status    Status  `json:"status"`
}

func publishSalesEvents(order Order) error {
	connectionString := os.Getenv("EVENT_HUB_CONNECTION_STRING")
	if connectionString == "" {
		return fmt.Errorf("EVENT_HUB_CONNECTION_STRING is not configured")
	}
	hubName := os.Getenv("EVENT_HUB_NAME")
	if hubName == "" {
		return fmt.Errorf("EVENT_HUB_NAME is not configured")
	}
	// An entity-scoped connection string already contains the hub name.
	for _, part := range strings.Split(connectionString, ";") {
		if k, v, ok := strings.Cut(part, "="); ok && strings.EqualFold(strings.TrimSpace(k), "EntityPath") {
			if strings.TrimSpace(v) != hubName {
				return fmt.Errorf("Event Hubs EntityPath does not match EVENT_HUB_NAME")
			}
			hubName = ""
			break
		}
	}
	producer, err := azeventhubs.NewProducerClientFromConnectionString(connectionString, hubName, nil)
	if err != nil {
		return fmt.Errorf("create Event Hubs producer: %w", err)
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = producer.Close(ctx)
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	batch, err := producer.NewEventDataBatch(ctx, nil)
	if err != nil {
		return fmt.Errorf("create sales event batch: %w", err)
	}
	for _, item := range order.Items {
		body, err := json.Marshal(SalesEvent{order.OrderID, item.Product, item.Quantity, item.Price, Complete})
		if err != nil {
			return err
		}
		if err := batch.AddEventData(&azeventhubs.EventData{Body: body}, nil); err != nil {
			return fmt.Errorf("add sales event: %w", err)
		}
	}
	if len(order.Items) == 0 {
		return fmt.Errorf("order has no items")
	}
	if err := producer.SendEventDataBatch(ctx, batch, nil); err != nil {
		return fmt.Errorf("send sales events: %w", err)
	}
	return nil
}
