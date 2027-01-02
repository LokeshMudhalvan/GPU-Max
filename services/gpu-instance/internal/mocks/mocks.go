package mocks

import (
	"errors"

	"github.com/NVIDIA/go-nvml/pkg/nvml"

	pb "github.com/LokeshMudhalvan/GPU-Max/proto/gpuinstance"
)

type MockDevice struct {
	nvml.Device
	Uuid string
	Ret  nvml.Return
}

func (m *MockDevice) GetUUID() (string, nvml.Return) {
	return m.Uuid, m.Ret
}

type MockInterface struct {
	nvml.Interface
	Count   int
	Ret     nvml.Return
	Devices []nvml.Device
}

func (m *MockInterface) Init() nvml.Return {
	return nvml.SUCCESS
}

func (m *MockInterface) DeviceGetCount() (int, nvml.Return) {
	return m.Count, m.Ret
}

func (m *MockInterface) DeviceGetHandleByIndex(index int) (nvml.Device, nvml.Return) {
	return m.Devices[index], m.Devices[index].(*MockDevice).Ret
}

type MockInstance struct {
	Uuid        string
	Kind        pb.GPUKind
	Err         bool
	TotalMemory uint64
	UsedMemory  uint64
	FreeMemory  uint64
}

func (m *MockInstance) GetUUID() string {
	return m.Uuid
}

func (m *MockInstance) GetKind() pb.GPUKind {
	return m.Kind
}

func (m *MockInstance) GetMemoryInfo() (nvml.Memory_v2, error) {
	if m.Err {
		return nvml.Memory_v2{}, errors.New("mock GetMemoryInfo error")
	}
	return nvml.Memory_v2{
		Total: m.TotalMemory,
		Used:  m.UsedMemory,
		Free:  m.FreeMemory,
	}, nil
}
