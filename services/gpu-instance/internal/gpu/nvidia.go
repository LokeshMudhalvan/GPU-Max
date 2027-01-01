package gpu

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	pb "github.com/LokeshMudhalvan/GPU-Max/proto/gpuinstance"
	"github.com/LokeshMudhalvan/GPU-Max/services/gpu-instance/internal/models"
	"github.com/NVIDIA/go-nvml/pkg/nvml"
)

var ErrInvalidGPUUUID = errors.New("GPU with uuid could not be found")

type NvidiaGPUController struct {
	nvml      nvml.Interface
	instances map[string]*NvidiaGPUInstance
}

func NewDefautlNvidiaGPUController() (*NvidiaGPUController, error) {
	return NewNvidiaGPUController(nvml.New())
}

func NewNvidiaGPUController(nvmlClient nvml.Interface) (*NvidiaGPUController, error) {
	if ret := nvmlClient.Init(); ret != nvml.SUCCESS {
		return nil, ret
	}
	return &NvidiaGPUController{
		nvml:      nvmlClient,
		instances: make(map[string]*NvidiaGPUInstance),
	}, nil
}

func (nc *NvidiaGPUController) GetInstances(ctx context.Context) ([]models.Instance, error) {
	var instances []models.Instance
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	count, ret := nc.nvml.DeviceGetCount()
	if ret != nvml.SUCCESS {
		return nil, ret
	}
	for i := 0; i < count; i++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		device, ret := nc.nvml.DeviceGetHandleByIndex(i)
		if ret != nvml.SUCCESS {
			slog.Warn("failed to get NVIDIA device handle by index. Skipping to next device.", "index", i, "reason", ret.String())
			continue
		}
		uuid, ret := device.GetUUID()
		if ret != nvml.SUCCESS {
			slog.Warn("failed to get NVIDIA device UUID by index. Skipping to next device", "index", i, "reason", ret.String())
			continue
		}
		_, ok := nc.instances[uuid]
		if !ok {
			instance, err := NewNvidiaGPUInstance(device)
			if err != nil {
				slog.Error("failed to create GPU instance. Skipping to the next GPU.", "error", err)
				continue
			}
			nc.instances[uuid] = instance
		}
	}
	for _, instance := range nc.instances {
		instances = append(instances, instance)
	}
	return instances, nil
}

func (nc *NvidiaGPUController) GetInstance(ctx context.Context, uuid string) (models.Instance, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	instance, ok := nc.instances[uuid]
	if !ok {
		return nil, ErrInvalidGPUUUID
	}
	return instance, nil
}

func (nc *NvidiaGPUController) Close() error {
	if ret := nc.nvml.Shutdown(); ret != nvml.SUCCESS {
		return ret
	}
	return nil
}

type NvidiaGPUInstance struct {
	uuid   string
	device nvml.Device
}

func NewNvidiaGPUInstance(device nvml.Device) (*NvidiaGPUInstance, error) {
	n := &NvidiaGPUInstance{
		device: device,
	}
	uuid, ret := device.GetUUID()
	if ret != nvml.SUCCESS {
		return nil, fmt.Errorf("failed to fetch NVIDIA GPU UUID: %s", ret.String())
	}
	n.uuid = uuid
	return n, nil
}

func (n *NvidiaGPUInstance) GetUUID() string {
	return n.uuid
}

func (n *NvidiaGPUInstance) GetMemoryInfo() (nvml.Memory_v2, error) {
	info, ret := n.device.GetMemoryInfo_v2()
	if ret != nvml.SUCCESS {
		return info, ret
	}
	return info, nil
}

func (n *NvidiaGPUInstance) GetKind() pb.GPUKind {
	return pb.GPUKind_NVIDIA
}
