package host

import (
	"context"
	"errors"
	"testing"
)

type mockMemoryProvider struct {
	info MemoryInfo
	err  error
}

func (m mockMemoryProvider) Memory(ctx context.Context) (MemoryInfo, error) {
	if err := ctx.Err(); err != nil {
		return MemoryInfo{}, err
	}

	return m.info, m.err
}

func TestMemoryInfoValidate(t *testing.T) {
	tests := []struct {
		name    string
		info    MemoryInfo
		wantErr bool
	}{
		{
			name: "valid memory",
			info: MemoryInfo{
				TotalBytes:     16 * 1024 * 1024 * 1024,
				AvailableBytes: 8 * 1024 * 1024 * 1024,
			},
		},
		{
			name:    "zero total memory",
			info:    MemoryInfo{},
			wantErr: true,
		},
		{
			name: "available exceeds total",
			info: MemoryInfo{
				TotalBytes:     4 * 1024 * 1024 * 1024,
				AvailableBytes: 8 * 1024 * 1024 * 1024,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.info.Validate()

			if (err != nil) != tt.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestMockMemoryProvider(t *testing.T) {
	provider := mockMemoryProvider{
		info: MemoryInfo{
			TotalBytes:     16 * 1024 * 1024 * 1024,
			AvailableBytes: 8 * 1024 * 1024 * 1024,
		},
	}

	info, err := provider.Memory(context.Background())
	if err != nil {
		t.Fatalf("Memory() error = %v", err)
	}

	if info.TotalBytes == 0 {
		t.Fatal("expected total memory to be greater than zero")
	}
}

func TestMemoryProviderCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	provider := mockMemoryProvider{}

	_, err := provider.Memory(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestMemoryProviderError(t *testing.T) {
	expectedErr := errors.New("memory unavailable")

	provider := mockMemoryProvider{
		err: expectedErr,
	}

	_, err := provider.Memory(context.Background())
	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected %v, got %v", expectedErr, err)
	}
}
