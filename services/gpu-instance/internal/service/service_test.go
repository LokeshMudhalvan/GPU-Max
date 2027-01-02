package service

import (
	"testing"

	pb "github.com/LokeshMudhalvan/GPU-Max/proto/gpuinstance"
	"github.com/LokeshMudhalvan/GPU-Max/services/gpu-instance/internal/mocks"
	"github.com/LokeshMudhalvan/GPU-Max/services/gpu-instance/internal/models"
	"google.golang.org/protobuf/proto"
)

func TestConvertInstanceToGPU(t *testing.T) {
	tests := []struct {
		name     string
		instance models.Instance
		wantErr  bool
		expected *pb.GPU
	}{
		{
			"test success",
			&mocks.MockInstance{
				Uuid:        "1",
				Kind:        pb.GPUKind_MOCK,
				Err:         false,
				TotalMemory: 123,
				FreeMemory:  23,
				UsedMemory:  100,
			},
			false,
			&pb.GPU{
				Uuid:        "1",
				Kind:        pb.GPUKind_MOCK,
				TotalMemory: 123,
				FreeMemory:  23,
				UsedMemory:  100,
			},
		},
		{
			"test failure",
			&mocks.MockInstance{
				Uuid:        "1",
				Kind:        pb.GPUKind_MOCK,
				Err:         true,
				TotalMemory: 123,
				FreeMemory:  23,
				UsedMemory:  100,
			},
			true,
			nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gpu, err := convertInstanceToGPU(tt.instance)
			if tt.wantErr && err == nil {
				t.Fatalf("expected an error, received none")
			} else if !tt.wantErr && err != nil {
				t.Fatalf("expected to not have an error, received error %v", err)
			}
			if !proto.Equal(tt.expected, gpu) {
				t.Fatalf("expected GPU %+v, got GPU %+v", tt.expected, gpu)
			}
		})
	}
}
