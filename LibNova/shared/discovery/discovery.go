package discovery

import "context"

// Service contains the details required to register a service with Consul.
type Service struct {
	Name    string
	ID      string
	Address string
	Port    int
	Tags    []string
}

// Client defines the common Consul discovery operations.
type Client interface {
	Register(service Service) error
	Deregister(serviceID string) error
	Discover(serviceName string) ([]Service, error)
	StartHealthCheck(ctx context.Context, serviceID string, healthURL string)
}
