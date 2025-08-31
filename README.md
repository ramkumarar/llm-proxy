# LLM Proxy

A Go-based LLM proxy that:

- Maps agent URLs to downstream gateway URLs based on configurable YAML
- Makes non-streaming downstream APIs appear as streaming to agents
- Uses YAML config in user's home directory with model mappings
- Provides CLI interface to start proxy and query available models
- Passes Bearer tokens to downstream (same token per environment)
- Ignores cert validation for downstream calls
- Has modular design for future environments

## Installation

```bash
go build -o llm-proxy ./cmd/llm-proxy
```

## Usage

```bash
# Start proxy server
./llm-proxy --port 8080

# List available models
./llm-proxy --list-models

# Specify custom config path
./llm-proxy --config /path/to/config.yaml
```

## Configuration

The proxy looks for a configuration file at `~/proxy/llm-proxy.yaml` by default. You can specify a different path using the `--config` flag.

Example configuration:

```yaml
environment:
  name: dev
  base_url: https://lmgateway.dev.net
  bearer_token: your-bearer-token-here
  skip_tls_verify: true

models:
  - name: gpt4
    provider: openai
    agent_path: /openai/gpt4/v1
    downstream_path: /genai/openai/gpt4l_dzstd/openai/deployments/gpt4l_dzstd_prod_weu_2025-04-14/chat/completions?api-version=2024-02-15-preview
  - name: gemini-2.5-pro
    provider: google
    agent_path: /google/gemini-2.5-pro/api/v1
    downstream_path: /genai/vertexai/gemini-2.5-pro/generateContent
  - name: claude-3-5-sonnet
    provider: anthropic
    agent_path: /anthropic/claude-3-5-sonnet/api/v1
    downstream_path: /genai/bedrock/anthropic-claude-3-5-sonnet-20240620/v1_0
```