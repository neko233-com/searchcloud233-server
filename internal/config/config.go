package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server  ServerConfig  `yaml:"server"`
	Cluster ClusterConfig `yaml:"cluster"`
	Storage StorageConfig `yaml:"storage"`
	Index   IndexConfig   `yaml:"index"`
	Tiering TieringConfig `yaml:"tiering"`
}

type ServerConfig struct {
	Addr     string `yaml:"addr"`
	RESTAddr string `yaml:"rest_addr"`
	DataDir  string `yaml:"data_dir"`
}

type ClusterConfig struct {
	NodeID string     `yaml:"node_id"`
	Seeds  []string   `yaml:"seeds"`
	Raft   RaftConfig `yaml:"raft"`
}

type RaftConfig struct {
	ElectionTick  int `yaml:"election_tick"`
	HeartbeatTick int `yaml:"heartbeat_tick"`
}

type StorageConfig struct {
	Tier string    `yaml:"tier"`
	LSM  LSMConfig `yaml:"lsm"`
}

type LSMConfig struct {
	MemtableSize          string `yaml:"memtable_size"`
	BloomFilterBits       int    `yaml:"bloom_filter_bits"`
	CompactionConcurrency int    `yaml:"compaction_concurrency"`
}

type IndexConfig struct {
	DefaultReplicas    int    `yaml:"default_replicas"`
	DefaultReplication string `yaml:"default_replication"`
}

type TieringConfig struct {
	AutoMigrate    bool `yaml:"auto_migrate"`
	HotToWarmDays  int  `yaml:"hot_to_warm_days"`
	WarmToColdDays int  `yaml:"warm_to_cold_days"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	cfg := &Config{}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}

func Default() *Config {
	return &Config{
		Server: ServerConfig{
			Addr:    "0.0.0.0:9000",
			DataDir: "/var/lib/searchcloud233",
		},
		Storage: StorageConfig{
			Tier: "ssd",
			LSM: LSMConfig{
				MemtableSize:          "64MB",
				BloomFilterBits:       10,
				CompactionConcurrency: 4,
			},
		},
		Index: IndexConfig{
			DefaultReplicas:    3,
			DefaultReplication: "sync",
		},
		Tiering: TieringConfig{
			AutoMigrate:    true,
			HotToWarmDays:  7,
			WarmToColdDays: 30,
		},
	}
}
