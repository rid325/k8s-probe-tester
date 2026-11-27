package probe

import (
	"testing"
	"time"
)

func TestConfigValidate(t *testing.T) {
	tests := []struct {
		name    string
		cfg     Config
		wantErr bool
	}{
		{
			name: "valid http probe",
			cfg: Config{
				Kind:             KindHTTP,
				Target:           "http://127.0.0.1:8080/healthz",
				Timeout:          2 * time.Second,
				Period:           5 * time.Second,
				FailureThreshold: 3,
				SuccessThreshold: 1,
				ExpectedStatus:   200,
			},
		},
		{
			name: "valid tcp probe",
			cfg: Config{
				Kind:             KindTCP,
				Target:           "127.0.0.1:5432",
				Timeout:          time.Second,
				FailureThreshold: 2,
				SuccessThreshold: 1,
			},
		},
		{
			name: "invalid kind",
			cfg: Config{
				Kind:             "grpc",
				Target:           "127.0.0.1:50051",
				Timeout:          time.Second,
				FailureThreshold: 1,
				SuccessThreshold: 1,
			},
			wantErr: true,
		},
		{
			name: "empty target",
			cfg: Config{
				Kind:             KindHTTP,
				Timeout:          time.Second,
				FailureThreshold: 1,
				SuccessThreshold: 1,
			},
			wantErr: true,
		},
		{
			name: "zero timeout",
			cfg: Config{
				Kind:             KindTCP,
				Target:           "127.0.0.1:6379",
				FailureThreshold: 1,
				SuccessThreshold: 1,
			},
			wantErr: true,
		},
		{
			name: "invalid failure threshold",
			cfg: Config{
				Kind:             KindTCP,
				Target:           "127.0.0.1:6379",
				Timeout:          time.Second,
				FailureThreshold: 0,
				SuccessThreshold: 1,
			},
			wantErr: true,
		},
		{
			name: "invalid expected status",
			cfg: Config{
				Kind:             KindHTTP,
				Target:           "http://localhost/health",
				Timeout:          time.Second,
				FailureThreshold: 1,
				SuccessThreshold: 1,
				ExpectedStatus:   700,
			},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.cfg.Validate()
			if (err != nil) != tc.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}
