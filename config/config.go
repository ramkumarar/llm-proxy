package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Config represents the proxy configuration
type Config struct {
	Environment Environment `yaml:"environment"`
	Models      []Model     `yaml:"models"`
}

// Environment represents the target environment configuration
type Environment struct {
	Name           string `yaml:"name"`
	BaseURL        string `yaml:"base_url"`
	BearerToken    string `yaml:"bearer_token"`
	SkipTLSVerify  bool   `yaml:"skip_tls_verify"`
}

// Model represents a model mapping configuration
type Model struct {
	Name           string `yaml:"name"`
	Provider       string `yaml:"provider"`
	AgentPath      string `yaml:"agent_path"`
	DownstreamPath string `yaml:"downstream_path"`
}

// Load reads and parses the configuration file
func Load(configPath string) (*Config, error) {
	// Ensure config directory exists
	configDir := filepath.Dir(configPath)
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create config directory: %w", err)
	}

	// Create default config if it doesn't exist
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		if err := createDefaultConfig(configPath); err != nil {
			return nil, fmt.Errorf("failed to create default config: %w", err)
		}
	}

	// Read config file
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	// Parse YAML
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	// Validate configuration
	if err := cfg.validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return &cfg, nil
}

// validate checks if the configuration is valid
func (c *Config) validate() error {
	if c.Environment.Name == "" {
		return fmt.Errorf("environment name is required")
	}
	if c.Environment.BaseURL == "" {
		return fmt.Errorf("environment base_url is required")
	}
	if c.Environment.BearerToken == "" {
		return fmt.Errorf("environment bearer_token is required")
	}
	if len(c.Models) == 0 {
		return fmt.Errorf("at least one model must be configured")
	}

	for i, model := range c.Models {
		if model.Name == "" {
			return fmt.Errorf("model[%d]: name is required", i)
		}
		if model.Provider == "" {
			return fmt.Errorf("model[%d]: provider is required", i)
		}
		if model.AgentPath == "" {
			return fmt.Errorf("model[%d]: agent_path is required", i)
		}
		if model.DownstreamPath == "" {
			return fmt.Errorf("model[%d]: downstream_path is required", i)
		}
	}

	return nil
}

// GetModelByAgentPath returns the model configuration for a given agent path
func (c *Config) GetModelByAgentPath(agentPath string) (*Model, bool) {
	for _, model := range c.Models {
		if model.AgentPath == agentPath {
			return &model, true
		}
	}
	return nil, false
}

// createDefaultConfig creates a default configuration file
func createDefaultConfig(configPath string) error {
	defaultConfig := Config{
		Environment: Environment{
			Name:          "dev",
			BaseURL:       "https://lmgateway.dev.net",
			BearerToken:   "your-bearer-token-here",
			SkipTLSVerify: true,
		},
		Models: []Model{
			{
				Name:           "gpt4",
				Provider:       "openai",
				AgentPath:      "/openai/gpt4/v1",
				DownstreamPath: "/genai/openai/gpt4l_dzstd/openai/deployments/gpt4l_dzstd_prod_weu_2025-04-14/chat/completions?api-version=2024-02-15-preview",
			},
			{
				Name:           "gemini-2.5-pro",
				Provider:       "google",
				AgentPath:      "/google/gemini-2.5-pro/api/v1",
				DownstreamPath: "/genai/vertexai/gemini-2.5-pro/generateContent",
			},
			{
				Name:           "claude-3-5-sonnet",
				Provider:       "anthropic",
				AgentPath:      "/anthropic/claude-3-5-sonnet/api/v1",
				DownstreamPath: "/genai/bedrock/anthropic-claude-3-5-sonnet-20240620/v1_0",
			},
		},
	}

	data, err := yaml.Marshal(&defaultConfig)
	if err != nil {
		return err
	}

	return os.WriteFile(configPath, data, 0644)
}