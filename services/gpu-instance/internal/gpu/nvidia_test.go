package gpu

import (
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
	return m.ret
}

func (m *mockInterface) DeviceGetCount() (int, nvml.Return) {
	return m.count, m.ret
}

func (m *mockInterface) DeviceGetHandleByIndex(index int) (nvml.Device, nvml.Return) {
	return m.devices[index], m.ret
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
}
