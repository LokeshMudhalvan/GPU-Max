package main

import (
	"log/slog"
	"net"
	"os"
	"strings"

	pb "github.com/LokeshMudhalvan/GPU-Max/proto/gpuinstance"
	"github.com/LokeshMudhalvan/GPU-Max/services/gpu-instance/internal/gpu"
	"github.com/LokeshMudhalvan/GPU-Max/services/gpu-instance/internal/server"
	"github.com/LokeshMudhalvan/GPU-Max/services/gpu-instance/internal/service"
	"github.com/joho/godotenv"
	"google.golang.org/grpc"
)

func main() {
	opts := slog.HandlerOptions{
		AddSource: true,
		Level:     slog.LevelDebug,
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &opts))
	slog.SetDefault(logger)
	if err := godotenv.Load(); err != nil {
		slog.Info("No .env file found, relying on system environment")
	}

	kind := strings.ToUpper(os.Getenv("GPU_KIND"))
	controller, err := gpu.GetGPUController(pb.GPUKind(pb.GPUKind_value[kind]))
	if err != nil {
		slog.Error("failed to get GPU controller", "kind", kind, "error", err)
		os.Exit(1)
	}

	svc := service.NewGPUService(controller)
	port := os.Getenv("LISTENER_PORT")
	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		slog.Error("failed to start listener", "port", port, "error", err)
		os.Exit(1)
	}

	ser := grpc.NewServer()
	s := server.NewGPUInstanceServer(svc)
	pb.RegisterGPUInstanceServiceServer(ser, s)
	slog.Info("grpc server is listening", "address", lis.Addr())
	if err := ser.Serve(lis); err != nil {
		slog.Error("failed to serve GRPC server", "error", err)
		os.Exit(1)
	}
}
