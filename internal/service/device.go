package service

import (
	"encoding/json"
	"fmt"

	"github.com/murilloimparavel/gowa-cli/internal/client"
)

// DeviceService handles device-related API operations.
type DeviceService struct {
	client *client.Client
}

// NewDeviceService creates a DeviceService backed by the given client.
func NewDeviceService(c *client.Client) *DeviceService {
	return &DeviceService{client: c}
}

// List returns all registered devices.
func (s *DeviceService) List() ([]map[string]interface{}, error) {
	resp, err := s.client.Get("/devices", nil)
	if err != nil {
		return nil, err
	}

	var devices []map[string]interface{}
	if err := json.Unmarshal(resp.Results, &devices); err != nil {
		return nil, fmt.Errorf("parsing device list: %w", err)
	}
	return devices, nil
}

// Status returns the connection status for the given device.
func (s *DeviceService) Status(deviceID string) (map[string]interface{}, error) {
	resp, err := s.client.Get("/devices/"+deviceID, nil)
	if err != nil {
		return nil, err
	}

	var status map[string]interface{}
	if err := json.Unmarshal(resp.Results, &status); err != nil {
		return nil, fmt.Errorf("parsing device status: %w", err)
	}
	return status, nil
}

// Login initiates a QR-code login for the given device and returns the raw
// JSON response (the caller in cmd/device.go unmarshals it).
func (s *DeviceService) Login(deviceID string) (json.RawMessage, error) {
	resp, err := s.client.Post("/devices/"+deviceID+"/login", nil)
	if err != nil {
		return nil, err
	}
	return resp.Results, nil
}
