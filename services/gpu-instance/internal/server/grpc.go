package server

import (
	"context"
	"log/slog"

	pb "github.com/LokeshMudhalvan/GPU-Max/proto/gpuinstance"
	"github.com/LokeshMudhalvan/GPU-Max/services/gpu-instance/internal/service"
)

type gpuInstanceServer struct {
	pb.UnimplementedGPUInstanceServiceServer
	service *service.GPUService
}

func NewGPUInstanceServer(service *service.GPUService) *gpuInstanceServer {
	return &gpuInstanceServer{
		service: service,
	}
}

func (g *gpuInstanceServer) GetGPUInstances(ctx context.Context, req *pb.GetGPUInstancesRequest) (*pb.GetGPUInstancesResponse, error) {
	gpus, err := g.service.GetGPUInstances(ctx)
	if err != nil {
		slog.Error("failed to get gpu instances", "error", err)
		return nil, err
	}
	return &pb.GetGPUInstancesResponse{
		Instances: gpus,
	}, nil
}

func (g *gpuInstanceServer) GetGPUInstance(ctx context.Context, req *pb.GetGPUInstanceRequest) (*pb.GetGPUInstanceResponse, error) {
	gpu, err := g.service.GetGPUInstance(ctx, req.Uuid)
	if err != nil {
		slog.Error("failed to get gpu instance", "uuid", gpu.Uuid, "error", err)
		return nil, err
	}
	return &pb.GetGPUInstanceResponse{
		Instance: gpu,
	}, nil
}

func (g *gpuInstanceServer) CheckHealth(ctx context.Context, req *pb.CheckHealthRequest) (*pb.CheckHealthResponse, error) {
	return &pb.CheckHealthResponse{Status: "healthy"}, nil
}
