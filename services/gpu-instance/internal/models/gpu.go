package models

import (
	"context"

	pb "github.com/LokeshMudhalvan/GPU-Max/proto/gpuinstance"
	"github.com/NVIDIA/go-nvml/pkg/nvml"
)

// The interface that exposes high level GPU API
type GPUController interface {
	// Method to get all GPU Instances
	GetInstances(context context.Context) ([]Instance, error)
	// Method to get a GPU Instance using UUID
	GetInstance(context context.Context, uuid string) (Instance, error)
	// Method to close the GPUController
	Close() error
}

// Represents a single GPU instance
type Instance interface {
	// Returns the GPU instance's UUID
	GetUUID() string
	// Returns a GPU instance's memory information
	GetMemoryInfo() (nvml.Memory_v2, error)
	// Returns the GPU kind
	GetKind() pb.GPUKind
}
