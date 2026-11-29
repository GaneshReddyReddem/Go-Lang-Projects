package discovery

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	consul "github.com/hashicorp/consul/api"
)

// consulClient implements the common Consul discovery operations.
type consulClient struct {
	client *consul.Client
	logger *slog.Logger
}

// NewClient creates a reusable Consul client.
func NewClient(consulAddress string, logger *slog.Logger) (Client, error) {
	if consulAddress == "" {
		return nil, fmt.Errorf("Consul address is required")
	}

	// Use the default logger when no logger is provided.
	if logger == nil {
		logger = slog.Default()
	}

	config := consul.DefaultConfig()
	config.Address = consulAddress

	client, err := consul.NewClient(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create Consul client: %w", err)
	}

	return &consulClient{
		client: client,
		logger: logger,
	}, nil
}

// Register adds a service and its TTL health check to Consul.
func (c *consulClient) Register(service Service) error {
	if service.Name == "" || service.ID == "" || service.Address == "" || service.Port <= 0 {
		return fmt.Errorf("service name, ID, address, and valid port are required")
	}

	checkID := "service:" + service.ID

	registration := &consul.AgentServiceRegistration{
		ID:      service.ID,
		Name:    service.Name,
		Address: service.Address,
		Port:    service.Port,
		Tags:    service.Tags,
		Check: &consul.AgentServiceCheck{
			CheckID:                        checkID,
			Name:                           service.Name + " health check",
			TTL:                            "1m",
			DeregisterCriticalServiceAfter: "3m",
		},
	}

	if err := c.client.Agent().ServiceRegister(registration); err != nil {
		return fmt.Errorf("failed to register service %s: %w", service.Name, err)
	}

	c.logger.Info(
		"Service registered with Consul",
		"service", service.Name,
		"service_id", service.ID,
		"address", service.Address,
		"port", service.Port,
	)

	return nil
}

// Deregister removes a service from Consul.
func (c *consulClient) Deregister(serviceID string) error {
	if serviceID == "" {
		return fmt.Errorf("service ID is required")
	}

	if err := c.client.Agent().ServiceDeregister(serviceID); err != nil {
		return fmt.Errorf("failed to deregister service %s: %w", serviceID, err)
	}

	c.logger.Info("Service deregistered from Consul", "service_id", serviceID)

	return nil
}

// Discover returns the healthy instances of a registered service.
func (c *consulClient) Discover(serviceName string) ([]Service, error) {
	if serviceName == "" {
		return nil, fmt.Errorf("service name is required")
	}

	entries, _, err := c.client.Health().Service(
		serviceName,
		"",
		true,
		&consul.QueryOptions{},
	)
	if err != nil {
		return nil, fmt.Errorf("failed to discover service %s: %w", serviceName, err)
	}

	services := make([]Service, 0, len(entries))

	for _, entry := range entries {
		services = append(services, Service{
			Name:    entry.Service.Service,
			ID:      entry.Service.ID,
			Address: entry.Service.Address,
			Port:    entry.Service.Port,
			Tags:    entry.Service.Tags,
		})
	}

	c.logger.Info(
		"Service discovery completed",
		"service", serviceName,
		"healthy_instances", len(services),
	)

	return services, nil
}

// StartHealthCheck checks the service every minute and updates its Consul TTL.
func (c *consulClient) StartHealthCheck(
	ctx context.Context,
	serviceID string,
	healthURL string,
) {
	go func() {
		ticker := time.NewTicker(time.Minute)
		defer ticker.Stop()

		checkID := "service:" + serviceID

		// Perform the first check immediately.
		c.checkHealth(ctx, checkID, healthURL)

		for {
			select {
			case <-ctx.Done():
				c.logger.Info("Health checking stopped", "service_id", serviceID)
				return

			case <-ticker.C:
				c.checkHealth(ctx, checkID, healthURL)
			}
		}
	}()
}

// checkHealth calls the service health endpoint and updates Consul.
func (c *consulClient) checkHealth(
	ctx context.Context,
	checkID string,
	healthURL string,
) {
	requestContext, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	request, err := http.NewRequestWithContext(
		requestContext,
		http.MethodGet,
		healthURL,
		nil,
	)
	if err != nil {
		c.failHealthCheck(checkID, err.Error())
		return
	}

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		c.failHealthCheck(checkID, err.Error())
		return
	}
	defer response.Body.Close()

	if response.StatusCode < 200 || response.StatusCode >= 300 {
		c.failHealthCheck(
			checkID,
			fmt.Sprintf("health endpoint returned status %d", response.StatusCode),
		)
		return
	}

	if err := c.client.Agent().PassTTL(checkID, "Service is healthy"); err != nil {
		c.logger.Error(
			"Failed to update Consul health status",
			"check_id", checkID,
			"error", err,
		)
		return
	}

	c.logger.Info("Service health check passed", "check_id", checkID)
}

// failHealthCheck marks the service as unhealthy in Consul.
func (c *consulClient) failHealthCheck(checkID string, reason string) {
	if err := c.client.Agent().FailTTL(checkID, reason); err != nil {
		c.logger.Error(
			"Failed to update Consul health status",
			"check_id", checkID,
			"error", err,
		)
		return
	}

	c.logger.Warn(
		"Service health check failed",
		"check_id", checkID,
		"reason", reason,
	)
}
