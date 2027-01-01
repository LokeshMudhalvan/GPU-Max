package gpu

import (
	"context"
	"testing"

	"github.com/NVIDIA/go-nvml/pkg/nvml"
)

type mockDevice struct {
	nvml.Device
	uuid string
	ret  nvml.Return
}

func (m *mockDevice) GetUUID() (string, nvml.Return) {
	return m.uuid, m.ret
}

type mockInterface struct {
	nvml.Interface
	count   int
	ret     nvml.Return
	devices []nvml.Device
}

func (m *mockInterface) Init() nvml.Return {
	return nvml.SUCCESS
}

func (m *mockInterface) DeviceGetCount() (int, nvml.Return) {
	return m.count, m.ret
}

func (m *mockInterface) DeviceGetHandleByIndex(index int) (nvml.Device, nvml.Return) {
	return m.devices[index], m.devices[index].(*mockDevice).ret
}

func TestNewNvidiaGPUInstance(t *testing.T) {
	tests := []struct {
		name    string
		device  nvml.Device
		wantErr bool
	}{
		{
			"test success",
			&mockDevice{
				uuid: "123",
				ret:  nvml.SUCCESS,
			},
			false,
		},
		{
			"test failure",
			&mockDevice{
				ret: nvml.ERROR_UNKNOWN,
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
		ctx           context.Context
		wantErr       bool
		expectedCount int
	}{
		{
			"test worker with single device",
			&mockInterface{
				count: 1,
				ret:   nvml.SUCCESS,
				devices: []nvml.Device{
					&mockDevice{
						uuid: "1",
						ret:  nvml.SUCCESS,
					},
				},
			},
			context.TODO(),
			false,
			1,
		},
		{
			"test worker with multiple devices",
			&mockInterface{
				count: 3,
				ret:   nvml.SUCCESS,
				devices: []nvml.Device{
					&mockDevice{
						uuid: "1",
						ret:  nvml.SUCCESS,
					},
					&mockDevice{
						uuid: "2",
						ret:  nvml.SUCCESS,
					},
					&mockDevice{
						uuid: "3",
						ret:  nvml.SUCCESS,
					},
				},
			},
			context.TODO(),
			false,
			3,
		},
		{
			"test failure due to DeviceGetCount",
			&mockInterface{
				count: 1,
				ret:   nvml.ERROR_UNKNOWN,
				devices: []nvml.Device{
					&mockDevice{
						uuid: "1",
						ret:  nvml.SUCCESS,
					},
				},
			},
			context.TODO(),
			true,
			0,
		},
		{
			"test behaviour due to failed DeviceGetHandleByIndex",
			&mockInterface{
				count: 3,
				ret:   nvml.SUCCESS,
				devices: []nvml.Device{
					&mockDevice{
						uuid: "1",
						ret:  nvml.ERROR_UNKNOWN,
					},
					&mockDevice{
						uuid: "2",
						ret:  nvml.SUCCESS,
					},
					&mockDevice{
						uuid: "3",
						ret:  nvml.SUCCESS,
					},
				},
			},
			context.TODO(),
			false,
			2,
		},
		{
			"test behaviour due to duplicate device",
			&mockInterface{
				count: 3,
				ret:   nvml.SUCCESS,
				devices: []nvml.Device{
					&mockDevice{
						uuid: "1",
						ret:  nvml.SUCCESS,
					},
					&mockDevice{
						uuid: "2",
						ret:  nvml.SUCCESS,
					},
					&mockDevice{
						uuid: "2",
						ret:  nvml.SUCCESS,
					},
				},
			},
			context.TODO(),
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
			instances, err := controller.GetInstances(tt.ctx)
			if len(instances) != tt.expectedCount {
				t.Fatalf("expected count: %d, receieved count: %d", tt.expectedCount, len(instances))
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("no error expected when getting instances. Got err %s", err)
			}
			if tt.wantErr && err == nil {
				t.Fatalf("expected an error, got none")
			}
		})
	}
}
