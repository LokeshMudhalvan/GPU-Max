package gpu

import (
	"errors"

	pb "github.com/LokeshMudhalvan/GPU-Max/proto/gpuinstance"
	"github.com/LokeshMudhalvan/GPU-Max/services/gpu-instance/internal/models"
)

var (
	gpuControllerCreatorRegistry = map[pb.GPUKind]GPUControllerCreator{
		pb.GPUKind_NVIDIA: NvidiaGPUControllerCreator{},
	}
	ErrUnknownGPUKind = errors.New("unknown GPU kind")
)

type GPUControllerCreator interface {
	createGPUController() (models.GPUController, error)
}

type NvidiaGPUControllerCreator struct{}

func (n NvidiaGPUControllerCreator) createGPUController() (models.GPUController, error) {
	return NewDefautlNvidiaGPUController()
}

func GetGPUController(gpuKind pb.GPUKind) (models.GPUController, error) {
	creator, ok := gpuControllerCreatorRegistry[gpuKind]
	if !ok {
		return nil, ErrUnknownGPUKind
	}
	return creator.createGPUController()
}
