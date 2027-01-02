package gpu

import (
	"errors"
	"testing"

	"github.com/LokeshMudhalvan/GPU-Max/services/gpu-instance/internal/mocks"
	"github.com/NVIDIA/go-nvml/pkg/nvml"
)

func TestNewNvidiaGPUInstance(t *testing.T) {
	tests := []struct {
		name    string
		device  nvml.Device
		wantErr bool
	}{
		{
			"test success",
			&mocks.MockDevice{
				Uuid: "123",
				Ret:  nvml.SUCCESS,
			},
			false,
		},
		{
			"test failure",
			&mocks.MockDevice{
				Ret: nvml.ERROR_UNKNOWN,
			},
			true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			instance, err := NewNvidiaGPUInstance(tt.device)
			if err == nil && tt.wantErr {
				t.Fatalf("expected an error")
			} else if err != nil && !tt.wantErr {
				t.Fatalf("unexpected error: %v", err)
			} else if !tt.wantErr && instance == nil {
				t.Fatalf("expected a non nil instance")
			}
		})
	}
}

func TestGetInstances(t *testing.T) {
	tests := []struct {
		name          string
		i             nvml.Interface
		wantErr       bool
		expectedCount int
	}{
		{
			"test worker with single device",
			&mocks.MockInterface{
				Count: 1,
				Ret:   nvml.SUCCESS,
				Devices: []nvml.Device{
					&mocks.MockDevice{
						Uuid: "1",
						Ret:  nvml.SUCCESS,
					},
				},
			},
			false,
			1,
		},
		{
			"test worker with multiple devices",
			&mocks.MockInterface{
				Count: 3,
				Ret:   nvml.SUCCESS,
				Devices: []nvml.Device{
					&mocks.MockDevice{
						Uuid: "1",
						Ret:  nvml.SUCCESS,
					},
					&mocks.MockDevice{
						Uuid: "2",
						Ret:  nvml.SUCCESS,
					},
					&mocks.MockDevice{
						Uuid: "3",
						Ret:  nvml.SUCCESS,
					},
				},
			},
			false,
			3,
		},
		{
			"test failure due to DeviceGetCount",
			&mocks.MockInterface{
				Count: 1,
				Ret:   nvml.ERROR_UNKNOWN,
				Devices: []nvml.Device{
					&mocks.MockDevice{
						Uuid: "1",
						Ret:  nvml.SUCCESS,
					},
				},
			},
			true,
			0,
		},
		{
			"test behaviour due to failed DeviceGetHandleByIndex",
			&mocks.MockInterface{
				Count: 3,
				Ret:   nvml.SUCCESS,
				Devices: []nvml.Device{
					&mocks.MockDevice{
						Uuid: "1",
						Ret:  nvml.ERROR_UNKNOWN,
					},
					&mocks.MockDevice{
						Uuid: "2",
						Ret:  nvml.SUCCESS,
					},
					&mocks.MockDevice{
						Uuid: "3",
						Ret:  nvml.SUCCESS,
					},
				},
			},
			false,
			2,
		},
		{
			"test behaviour due to duplicate device",
			&mocks.MockInterface{
				Count: 3,
				Ret:   nvml.SUCCESS,
				Devices: []nvml.Device{
					&mocks.MockDevice{
						Uuid: "1",
						Ret:  nvml.SUCCESS,
					},
					&mocks.MockDevice{
						Uuid: "2",
						Ret:  nvml.SUCCESS,
					},
					&mocks.MockDevice{
						Uuid: "2",
						Ret:  nvml.SUCCESS,
					},
				},
			},
			false,
			2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			controller, err := NewNvidiaGPUController(tt.i)
			if err != nil {
				t.Fatalf("unexpected error creating Nvidia GPU controller")
			}
			instances, err := controller.GetInstances(t.Context())
			if len(instances) != tt.expectedCount {
				t.Fatalf("expected count: %d, receieved count: %d", tt.expectedCount, len(instances))
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("no error expected when getting instances. Got err %v", err)
			}
			if tt.wantErr && err == nil {
				t.Fatalf("expected an error, got none")
			}
		})
	}
}

func TestGetInstance(t *testing.T) {
	tests := []struct {
		name    string
		uuid    string
		wantErr bool
	}{
		{
			"Test valid GPU UUID",
			"1",
			false,
		},
		{
			"Test invalid GPU UUID",
			"10",
			true,
		},
	}
	i := &mocks.MockInterface{
		Count: 3,
		Ret:   nvml.SUCCESS,
		Devices: []nvml.Device{
			&mocks.MockDevice{
				Uuid: "1",
				Ret:  nvml.SUCCESS,
			},
			&mocks.MockDevice{
				Uuid: "2",
				Ret:  nvml.SUCCESS,
			},
			&mocks.MockDevice{
				Uuid: "3",
				Ret:  nvml.SUCCESS,
			},
		},
	}

	controller, err := NewNvidiaGPUController(i)
	if err != nil {
		t.Fatalf("unexpected error creating Nvidia GPU controller: %v", err)
	}
	if _, err = controller.GetInstances(t.Context()); err != nil {
		t.Fatalf("unexpected error trying to get GPU instances: %v", err)
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			instance, err := controller.GetInstance(t.Context(), tt.uuid)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected to get an error, receieved no error")
				}
				if !errors.Is(err, ErrInvalidGPUUUID) {
					t.Fatalf("unexpected error type returned. Expected an ErrInvalidGPUUUID")
				}
				if instance != nil {
					t.Fatalf("expected to get a nil instance on error, receieved a non nil instance")
				}
			} else {
				if err != nil {
					t.Fatalf("no error expected when getting an instance. Got err %v", err)
				}
				if instance == nil {
					t.Fatalf("expected to get an instance, receieved nil instead")
				}
				if instance.GetUUID() != tt.uuid {
					t.Fatalf("expected an instance with UUID: %s. Received an instance with UUID: %s", tt.uuid, instance.GetUUID())
				}
			}
		})
	}
}
