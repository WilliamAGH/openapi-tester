package core

import (
	"flag"
	"fmt"
	"os"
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
	}

	return args
}
