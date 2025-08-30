# OpenAPI Endpoint Testing Tool

[![Go Version](https://img.shields.io/badge/go-1.21+-blue.svg)](https://golang.org)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

A standalone TUI (Terminal User Interface) application for comprehensive API endpoint testing using OpenAPI specifications. Built with Go and Bubble Tea for a beautiful, cross-platform testing experience.

## ✨ Features

- **🔄 Dynamic OpenAPI Integration**: Automatically fetch and parse OpenAPI specifications from any URL
- **🎨 Beautiful Terminal Interface**: Real-time testing progress with color-coded status indicators
- **⚡ Concurrent Testing**: Configurable concurrency with intelligent rate limiting
- **🔐 Authentication Support**: Bearer tokens, API keys, Basic auth, and custom headers
- **🔁 Retry Logic**: Exponential backoff with configurable retry attempts
- **🏷️ Tag-Based Organization**: Group endpoints by OpenAPI tags into logical domains
- **📊 Progress Tracking**: Live progress bars and countdown timers
- **📤 Export Capabilities**: JSON, CSV, and HTML report generation
- **⚙️ Configuration Management**: YAML-based configuration with environment variable support
- **🖥️ Interactive TUI**: User-friendly interface for configuration and testing

## 🚀 Quick Start

### Installation

#### Option 1: Download Binary (Recommended)

```bash
# Download the latest release for your platform
curl -L https://github.com/williamcallahan/openapi-tester/releases/latest/download/openapi-tester-$(uname -s)-$(uname -m).tar.gz | tar xz
sudo mv openapi-tester /usr/local/bin/
```

#### Option 2: Build from Source

```bash
# Clone the repository
git clone https://github.com/williamcallahan/openapi-tester.git
cd openapi-tester

# Build the application
go build ./cmd/openapi-tester

# Optional: Install globally
sudo mv openapi-tester /usr/local/bin/
```

### Basic Usage

```bash
# Test an OpenAPI specification
openapi-tester https://petstore.swagger.io/v2/swagger.json

# With authentication
openapi-tester --auth-token "your-jwt-token" https://api.example.com/v3/api-docs

# Interactive TUI mode
openapi-tester
```

## 📖 Usage

### Command Line Interface

```bash
openapi-tester [OPTIONS] [URL]

Options:
  -c, --config FILE       Path to configuration file (default: ~/.openapi-tester/config.yaml)
  -o, --output DIR        Output directory for results (default: ./results)
  --concurrency INT       Number of concurrent requests (default: 5)
  --timeout INT           Request timeout in seconds (default: 10)
  --auth-token TOKEN      Bearer token for authentication
  --api-key KEY           API key for authentication
  --client-secret SECRET  Client secret for rate limit bypass
  --include-auth          Include endpoints requiring authentication
  --debug                 Enable debug output
  --json                  Output results as JSON
  --csv                   Output results as CSV
  --html                  Generate HTML report
  --no-tui                Force non-interactive mode
  -h, --help              Show help message
  -v, --version           Show version information
```

### Interactive TUI Mode

When run without arguments, openapi-tester launches an interactive terminal interface:

```bash
openapi-tester
```

**TUI Controls:**
- `↑/↓` or `k/j` - Navigate menu
- `Enter` - Select option
- `q` or `Ctrl+C` - Quit
- `Backspace` - Delete in input fields

### Configuration

Create a configuration file at `~/.openapi-tester/config.yaml`:

```yaml
version: "1.0"

# Default OpenAPI URL
openapi:
  default_url: "http://localhost:8080/v3/api-docs"
  timeout: 10
  retry_attempts: 3

# Authentication settings
authentication:
  method: "bearer"  # none, bearer, api_key, basic, custom
  token_env: "AUTH_TOKEN"
  api_key_header: "X-Client-Secret"
  api_key_env: "CLIENT_SECRET"

# Testing preferences
testing:
  concurrency: 5
  include_auth_endpoints: false
  cache_detection: true
  response_validation: true

# UI preferences
ui:
  theme: "auto"  # dark, light, auto
  show_progress: true
  show_response_times: true

# Recent URLs (managed automatically)
recent_urls:
  - "http://localhost:8080/v3/api-docs"
```

### Examples

#### Test a Local API
```bash
openapi-tester http://localhost:8080/v3/api-docs
```

#### Test with Authentication
```bash
# Using bearer token
openapi-tester --auth-token "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..." https://api.example.com/v3/api-docs

# Using API key
openapi-tester --api-key "your-api-key" https://api.example.com/v3/api-docs

# Using environment variables
export AUTH_TOKEN="your-token"
openapi-tester https://api.example.com/v3/api-docs
```

#### Advanced Testing
```bash
openapi-tester \
  --config ~/.openapi-tester/prod.yaml \
  --concurrency 10 \
  --timeout 15 \
  --include-auth \
  --client-secret "secret123" \
  --output ./test-results \
  --html \
  https://prod-api.example.com/v3/api-docs
```

#### Generate Reports
```bash
# JSON output
openapi-tester --json https://api.example.com/v3/api-docs > results.json

# CSV output
openapi-tester --csv https://api.example.com/v3/api-docs > results.csv

# HTML report
openapi-tester --html --output ./reports https://api.example.com/v3/api-docs
```

## 🏗️ Architecture

```
openapi-tester/
├── cmd/openapi-tester/          # Application entry point
├── internal/
│   ├── api/                     # HTTP client and OpenAPI parsing
│   │   ├── client.go           # HTTP client with retry/rate limiting
│   │   ├── spec.go             # OpenAPI spec parsing
│   │   └── auth.go             # Authentication handlers
│   ├── ui/                     # Bubble Tea TUI components
│   │   ├── model.go            # Application state & updates
│   │   └── views.go            # UI rendering components
│   ├── core/                   # Testing engine and configuration
│   │   ├── config.go           # Configuration management
│   │   ├── tester.go           # Test orchestration
│   │   └── args.go             # CLI argument parsing
│   └── utils/                  # Utilities
│       ├── retry.go            # Retry logic with backoff
│       └── ratelimit.go        # Rate limiting implementation
├── configs/                    # Configuration files
│   ├── default.yaml
│   └── examples/
└── README.md
```

## 🔧 Development

### Prerequisites

- Go 1.21 or later
- Terminal with 256-color support (recommended)

### Building

```bash
# Clone the repository
git clone https://github.com/williamcallahan/openapi-tester.git
cd openapi-tester

# Install dependencies
go mod tidy

# Build the application
go build ./cmd/openapi-tester

# Run tests
go test ./...
```

### Cross-Platform Building

```bash
# Build for multiple platforms
GOOS=linux GOARCH=amd64 go build ./cmd/openapi-tester
GOOS=darwin GOARCH=amd64 go build ./cmd/openapi-tester
GOOS=windows GOARCH=amd64 go build ./cmd/openapi-tester
```

## 🤝 Contributing

We welcome contributions! Please see our [Contributing Guide](CONTRIBUTING.md) for details.

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

### Development Guidelines

- Follow Go best practices and conventions
- Add tests for new features
- Update documentation as needed
- Ensure cross-platform compatibility

## 📊 Example Output

```
OpenAPI Tester v1.0
Testing URL: https://petstore.swagger.io/v2/swagger.json
Fetching OpenAPI specification...
Starting tests...

=== Test Results Summary ===

pet: 8/8 completed ✓
  GET /pet/findByTags ✓ - 277.288541ms
  GET /pet/{petId} ✓ - 421.295791ms
  POST /pet/{petId} ✓ - 50.630333ms
  DELETE /pet/{petId} ✓ - 134.466959ms
  POST /pet/{petId}/uploadImage ✓ - 136.261875ms
  POST /pet ✓ - 135.26575ms
  PUT /pet ✓ - 134.843417ms
  GET /pet/findByStatus ✓ - 527.787333ms

store: 4/4 completed ✓
  GET /store/inventory ✓ - 463.519458ms
  POST /store/order ✓ - 132.614ms
  GET /store/order/{orderId} ✓ - 500.332125ms
  DELETE /store/order/{orderId} ✓ - 155.02875ms

user: 8/8 completed ✓
  POST /user/createWithList ✓ - 149.707042ms
  GET /user/{username} ✓ - 456.341583ms
  PUT /user/{username} ✓ - 151.198666ms
  DELETE /user/{username} ✓ - 161.329917ms
  GET /user/login ✓ - 520.900333ms
  GET /user/logout ✓ - 434.374334ms
  POST /user/createWithArray ✓ - 48.467334ms
  POST /user ✓ - 46.644791ms

=== Summary ===
Total Endpoints: 20
Passed: 20
Failed: 0
Testing completed!
```

## 📝 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 👨‍💻 Author

**William Callahan**
- Website: [https://williamcallahan.com](https://williamcallahan.com)
- GitHub: [@williamcallahan](https://github.com/williamcallahan)

## 🙏 Acknowledgments

- [Bubble Tea](https://github.com/charmbracelet/bubbletea) - The terminal app framework
- [Charm](https://charm.sh/) - For the amazing Go libraries
- [OpenAPI Specification](https://swagger.io/specification/) - The API specification standard

## 🐛 Issues & Support

- 🐛 [Report a Bug](https://github.com/williamcallahan/openapi-tester/issues)
- 💡 [Request a Feature](https://github.com/williamcallahan/openapi-tester/issues)
- 📖 [Documentation](https://github.com/williamcallahan/openapi-tester/wiki)
- 💬 [Discussions](https://github.com/williamcallahan/openapi-tester/discussions)

## 📈 Roadmap

- [ ] Advanced parameter generation from OpenAPI examples
- [ ] Response schema validation
- [ ] Performance metrics and analysis
- [ ] CI/CD integration (JUnit XML output)
- [ ] Plugin system for custom test logic
- [ ] Web-based report viewer
- [ ] Import/export test scenarios
- [ ] GraphQL support
- [ ] Custom test assertions
- [ ] Load testing capabilities

---

<p align="center">
  <em>Built with ❤️ using Go and Bubble Tea</em>
</p>