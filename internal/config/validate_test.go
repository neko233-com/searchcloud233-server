package config

import "testing"

func TestConfigValidation(t *testing.T) {
	tests := []struct {
		name    string
		cfg     Config
		wantErr bool
	}{
		{
			name: "valid config",
			cfg: Config{
				Server:  ServerConfig{Addr: "0.0.0.0:9000", DataDir: "/data"},
				Storage: StorageConfig{Tier: "ssd"},
				Index:   IndexConfig{DefaultReplicas: 3, DefaultReplication: "sync"},
				Tiering: TieringConfig{HotToWarmDays: 7, WarmToColdDays: 30},
			},
			wantErr: false,
		},
		{
			name: "missing addr",
			cfg: Config{
				Server:  ServerConfig{DataDir: "/data"},
				Storage: StorageConfig{Tier: "ssd"},
				Index:   IndexConfig{DefaultReplicas: 3, DefaultReplication: "sync"},
				Tiering: TieringConfig{HotToWarmDays: 7, WarmToColdDays: 30},
			},
			wantErr: true,
		},
		{
			name: "invalid tier",
			cfg: Config{
				Server:  ServerConfig{Addr: "0.0.0.0:9000", DataDir: "/data"},
				Storage: StorageConfig{Tier: "invalid"},
				Index:   IndexConfig{DefaultReplicas: 3, DefaultReplication: "sync"},
				Tiering: TieringConfig{HotToWarmDays: 7, WarmToColdDays: 30},
			},
			wantErr: true,
		},
		{
			name: "invalid replication",
			cfg: Config{
				Server:  ServerConfig{Addr: "0.0.0.0:9000", DataDir: "/data"},
				Storage: StorageConfig{Tier: "ssd"},
				Index:   IndexConfig{DefaultReplicas: 3, DefaultReplication: "invalid"},
				Tiering: TieringConfig{HotToWarmDays: 7, WarmToColdDays: 30},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.cfg.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
