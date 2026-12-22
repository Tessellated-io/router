package file

import (
	"fmt"
	"os"
	"path/filepath"

	"go.yaml.in/yaml/v3"

	"github.com/tessellated-io/pickaxe/config"
	"github.com/tessellated-io/pickaxe/file"
	"github.com/tessellated-io/pickaxe/log"
)

type Config struct {
	Networks []NetworkConfig `yaml:"networks"`
}

type NetworkConfig struct {
	ChainID      string `yaml:"chain_id"`
	GrpcEndpoint string `yaml:"grpc"`
}

// Parse a file into a UserConfig
func parseConfig(filename string) (*Config, error) {
	normalizedPath, err := file.NormalizePath(filename)
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(normalizedPath)
	if err != nil {
		return nil, err
	}

	config := &Config{}
	err = yaml.Unmarshal(data, config)
	if err != nil {
		return nil, err
	}

	return config, nil
}

// Write an example config file.
func InitializeConfigFile(filename, configurationDirectory string, logger *log.Logger) error {
	networks := []NetworkConfig{
		{
			ChainID:      "cosmoshub-4",
			GrpcEndpoint: "tcp://cosmos.rpc.directory",
		},
		{
			ChainID:      "osmosis-1",
			GrpcEndpoint: "tcp://osmosis.rpc.directory",
		},
	}

	routerConfig := Config{
		Networks: networks,
	}

	// Create folder if needed
	normalized, err := file.NormalizePath(configurationDirectory)
	if err != nil {
		return err
	}
	err = file.CreateDirectoryIfNeeded(normalized)
	if err != nil {
		return err
	}

	routerConfigFile := filepath.Join(normalized, filename)
	header := "This is a file to route chain IDs to RPC endpoints"

	data, err := config.MarshalWithComments(routerConfig, header)
	if err != nil {
		return fmt.Errorf("unable to marshal router configuration: %w", err)
	}

	return file.SafeWrite(routerConfigFile, data, logger)
}
