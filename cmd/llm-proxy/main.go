package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/llm-proxy/config"
	"github.com/llm-proxy/proxy"
)

func main() {
	var (
		port       = flag.String("port", "8080", "Proxy server port")
		configPath = flag.String("config", "", "Path to configuration file (default: ~/proxy/llm-proxy.yaml)")
		listModels = flag.Bool("list-models", false, "List available models and their agent URLs")
	)
	flag.Parse()

	// Determine config path
	if *configPath == "" {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			log.Fatalf("Failed to get user home directory: %v", err)
		}
		*configPath = filepath.Join(homeDir, "proxy", "llm-proxy.yaml")
	}

	// Load configuration
	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Handle list models command
	if *listModels {
		listAvailableModels(cfg)
		return
	}

	// Start proxy server
	proxyServer := proxy.New(cfg)
	log.Printf("Starting LLM Proxy on port %s", *port)
	log.Printf("Using configuration: %s", *configPath)
	
	if err := proxyServer.Start(*port); err != nil {
		log.Fatalf("Failed to start proxy server: %v", err)
	}
}

func listAvailableModels(cfg *config.Config) {
	fmt.Printf("Available Models in Environment: %s\n", cfg.Environment.Name)
	fmt.Printf("Base URL: %s\n", cfg.Environment.BaseURL)
	fmt.Println("\nModel Mappings:")
	fmt.Println("================")
	
	for _, model := range cfg.Models {
		fmt.Printf("Model: %s\n", model.Name)
		fmt.Printf("  Agent URL: http://localhost:%d%s\n", 8080, model.AgentPath)
		fmt.Printf("  Downstream: %s%s\n", cfg.Environment.BaseURL, model.DownstreamPath)
		fmt.Printf("  Provider: %s\n", model.Provider)
		fmt.Println()
	}
}