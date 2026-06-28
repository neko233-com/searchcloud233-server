package config

import (
	"fmt"
	"net"
	"strconv"
	"strings"
)

func (c *Config) Validate() error {
	if c.Server.Addr == "" {
		return fmt.Errorf("server.addr is required")
	}

	host, port, err := net.SplitHostPort(c.Server.Addr)
	if err != nil {
		return fmt.Errorf("server.addr invalid: %w", err)
	}
	if host == "" {
		return fmt.Errorf("server.addr host cannot be empty")
	}
	if p, err := strconv.Atoi(port); err != nil || p < 1 || p > 65535 {
		return fmt.Errorf("server.addr port must be 1-65535")
	}

	if c.Server.DataDir == "" {
		return fmt.Errorf("server.data_dir is required")
	}

	if c.Storage.Tier != "ssd" && c.Storage.Tier != "hdd" && c.Storage.Tier != "object" {
		return fmt.Errorf("storage.tier must be ssd, hdd, or object")
	}

	if c.Index.DefaultReplicas < 1 {
		return fmt.Errorf("index.default_replicas must be >= 1")
	}

	if c.Index.DefaultReplication != "sync" && c.Index.DefaultReplication != "async" {
		return fmt.Errorf("index.default_replication must be sync or async")
	}

	if c.Tiering.HotToWarmDays < 1 {
		return fmt.Errorf("tiering.hot_to_warm_days must be >= 1")
	}

	if c.Tiering.WarmToColdDays < c.Tiering.HotToWarmDays {
		return fmt.Errorf("tiering.warm_to_cold_days must be >= hot_to_warm_days")
	}

	return nil
}

func (c *Config) String() string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Server: %s (data: %s)\n", c.Server.Addr, c.Server.DataDir))
	sb.WriteString(fmt.Sprintf("Storage: %s tier\n", c.Storage.Tier))
	sb.WriteString(fmt.Sprintf("Index: %d replicas, %s replication\n", c.Index.DefaultReplicas, c.Index.DefaultReplication))
	sb.WriteString(fmt.Sprintf("Tiering: auto=%v, hot->warm=%dd, warm->cold=%dd\n",
		c.Tiering.AutoMigrate, c.Tiering.HotToWarmDays, c.Tiering.WarmToColdDays))
	return sb.String()
}
