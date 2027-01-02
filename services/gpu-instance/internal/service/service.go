package service

import (
	"context"

	pb "github.com/LokeshMudhalvan/GPU-Max/proto/gpuinstance"
	"github.com/LokeshMudhalvan/GPU-Max/services/gpu-instance/internal/models"
)

type GPUService struct {
	gpuController models.GPUController
}

func NewGPUService(controller models.GPUController) *GPUService {
	return &GPUService{
		gpuController: controller,
	}
}

func (g *GPUService) GetGPUInstances(ctx context.Context) ([]*pb.GPU, error) {
	var gpus []*pb.GPU
	instances, err := g.gpuController.GetInstances(ctx)
	if err != nil {
		return gpus, err
	}
	for _, instance := range instances {
		gpu, err := convertInstanceToGPU(instance)
		if err != nil {
			return gpus, err
		}
		gpus = append(gpus, gpu)
	}
	return gpus, nil
}

func (g *GPUService) GetGPUInstance(ctx context.Context, uuid string) (*pb.GPU, error) {
	instance, err := g.gpuController.GetInstance(ctx, uuid)
	if err != nil {
		return nil, err
	}
	return convertInstanceToGPU(instance)
}

func convertInstanceToGPU(instance models.Instance) (*pb.GPU, error) {
	memoryInfo, err := instance.GetMemoryInfo()
	if err != nil {
		return nil, err
	}
	return &pb.GPU{
		Uuid:        instance.GetUUID(),
		Kind:        instance.GetKind(),
		FreeMemory:  memoryInfo.Free,
		TotalMemory: memoryInfo.Total,
		UsedMemory:  memoryInfo.Used,
	}, nil
}
