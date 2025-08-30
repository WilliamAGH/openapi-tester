package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
	"openapi-tester/internal/core"
	"openapi-tester/internal/ui"
)

// Arguments holds parsed command line arguments
type Arguments struct {
	url          string
	configFile   string
	outputDir    string
	concurrency  int
	timeout      int
	authToken    string
	apiKey       string
	clientSecret string
	includeAuth  bool
	debug        bool
	jsonOutput   bool
	csvOutput    bool
	htmlOutput   bool
	noTUI        bool
	help         bool
	version      bool
}

// parseArgs parses command line arguments
func parseArgs() *Arguments {
	args := &Arguments{}

	// Define flags
	flag.StringVar(&args.configFile, "config", "", "Path to configuration file")
	flag.StringVar(&args.configFile, "c", "", "Path to configuration file (short)")
	flag.StringVar(&args.outputDir, "output", "./results", "Output directory for results")
	flag.StringVar(&args.outputDir, "o", "./results", "Output directory for results (short)")
	flag.IntVar(&args.concurrency, "concurrency", 5, "Number of concurrent requests")
	flag.IntVar(&args.timeout, "timeout", 10, "Request timeout in seconds")
	flag.StringVar(&args.authToken, "auth-token", "", "Bearer token for authentication")
	flag.StringVar(&args.apiKey, "api-key", "", "API key for authentication")
	flag.StringVar(&args.clientSecret, "client-secret", "", "Client secret for rate limit bypass")
	flag.BoolVar(&args.includeAuth, "include-auth", false, "Include endpoints requiring authentication")
	flag.BoolVar(&args.debug, "debug", false, "Enable debug output")
	flag.BoolVar(&args.jsonOutput, "json", false, "Output results as JSON")
	flag.BoolVar(&args.csvOutput, "csv", false, "Output results as CSV")
	flag.BoolVar(&args.htmlOutput, "html", false, "Generate HTML report")
	flag.BoolVar(&args.noTUI, "no-tui", false, "Force non-interactive mode")
	flag.BoolVar(&args.help, "help", false, "Show help message")
	flag.BoolVar(&args.help, "h", false, "Show help message (short)")
	flag.BoolVar(&args.version, "version", false, "Show version information")
	flag.BoolVar(&args.version, "v", false, "Show version information (short)")

	// Custom usage function
	flag.Usage = func() {
		fmt.Printf("OpenAPI Tester v1.0\n\n")
		fmt.Printf("Usage:\n")
		fmt.Printf("  openapi-tester [OPTIONS] [URL]\n\n")
		fmt.Printf("Arguments:\n")
		fmt.Printf("  URL    OpenAPI specification URL (optional in TUI mode)\n\n")
		fmt.Printf("Options:\n")
		flag.PrintDefaults()
		fmt.Printf("\nExamples:\n")
		fmt.Printf("  openapi-tester                                    # Launch TUI mode\n")
		fmt.Printf("  openapi-tester http://localhost:8080/v3/api-docs  # Direct testing\n")
		fmt.Printf("  openapi-tester --config custom.yaml URL          # Custom config\n")
		fmt.Printf("  openapi-tester --auth-token TOKEN URL             # With authentication\n")
	}

	// Parse flags
	flag.Parse()

	// Handle help and version
	if args.help {
		flag.Usage()
		os.Exit(0)
	}

	if args.version {
		fmt.Println("OpenAPI Tester v1.0")
		os.Exit(0)
	}

	// Get positional arguments
	positional := flag.Args()
	if len(positional) > 0 {
		args.url = positional[0]
	} else {
		// Set default URL if no URL provided
		args.url = "http://localhost:8080/v3/api-docs"
	}

	return args
}

func main() {
	// Parse command line arguments
	args := parseArgs()

	// Determine mode based on arguments
	if args.noTUI || args.url != "" {
		// Direct mode - run tests immediately
		runDirectMode(args)
	} else {
		// TUI mode - interactive interface
		runTUIMode(args)
	}
}

func runTUIMode(args *Arguments) {
	// Initialize the TUI application
	p := tea.NewProgram(ui.NewTUIModel(args))

	if _, err := p.Run(); err != nil {
		fmt.Printf("Error running program: %v", err)
		os.Exit(1)
	}
}

func runDirectMode(args *Arguments) {
	fmt.Printf("OpenAPI Tester v1.0\n")
	fmt.Printf("Testing URL: %s\n", args.url)

	// Load configuration
	config := loadConfiguration(args)

	// Initialize tester
	tester := core.NewTester()
	tester.SetConfig(config)

	// Load OpenAPI spec
	fmt.Printf("Fetching OpenAPI specification...\n")
	err := tester.LoadOpenAPISpec(args.url)
	if err != nil {
		fmt.Printf("❌ Error: Failed to load OpenAPI spec: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("✅ Successfully loaded OpenAPI specification\n")

	// Start testing
	fmt.Printf("Starting tests...\n")
	if err := tester.StartTesting(); err != nil {
		fmt.Printf("Error: Failed to start testing: %v\n", err)
		os.Exit(1)
	}

	// Display results
	results := tester.GetResults()
	displayResults(results)

	fmt.Printf("Testing completed!\n")
}

func loadConfiguration(args *Arguments) *core.Config {
	config := core.NewConfig()

	// Load from config file if specified
	if args.configFile != "" {
		if err := config.LoadFromFile(args.configFile); err != nil {
			fmt.Printf("Warning: Failed to load config file %s: %v\n", args.configFile, err)
		}
	} else {
		// Try default config locations
		defaultPaths := []string{
			filepath.Join(os.Getenv("HOME"), ".openapi-tester", "config.yaml"),
			"./config.yaml",
		}

		for _, path := range defaultPaths {
			if err := config.LoadFromFile(path); err == nil {
				break
			}
		}
	}

	// Override with command line arguments
	if args.url != "" {
		config.OpenAPI.URL = args.url
	}
	if args.concurrency > 0 {
		config.Testing.Concurrency = args.concurrency
	}
	if args.timeout > 0 {
		config.OpenAPI.Timeout = args.timeout
	}
	if args.authToken != "" {
		config.Authentication.Method = "bearer"
		config.Authentication.Token = args.authToken
	}
	if args.apiKey != "" {
		config.Authentication.Method = "api_key"
		config.Authentication.APIKeyValue = args.apiKey
	}
	if args.clientSecret != "" {
		config.RateLimiting.BypassSecret = args.clientSecret
	}
	if args.includeAuth {
		config.Testing.IncludeAuthEndpoints = true
	}

	return config
}

func displayResults(results map[string]*core.DomainResult) {
	totalEndpoints := 0
	totalPassed := 0
	totalFailed := 0

	fmt.Printf("\n=== Test Results Summary ===\n")

	for domain, result := range results {
		fmt.Printf("\n%s: %d/%d completed", domain, result.Completed, result.Total)
		if result.Status == "completed" {
			fmt.Printf(" ✓")
		} else if result.Status == "failed" {
			fmt.Printf(" ✗")
		}

		totalEndpoints += result.Total
		totalPassed += result.Completed

		// Show individual test results
		for _, testResult := range result.Results {
			status := "✓"
			if testResult.Error != nil {
				status = "✗"
				totalFailed++
			}

			fmt.Printf("  %s %s %s - %v\n",
				testResult.Endpoint.Method,
				testResult.Endpoint.Path,
				status,
				testResult.ResponseTime)
		}
	}

	fmt.Printf("\n=== Summary ===\n")
	fmt.Printf("Total Endpoints: %d\n", totalEndpoints)
	fmt.Printf("Passed: %d\n", totalPassed)
	fmt.Printf("Failed: %d\n", totalFailed)
}
