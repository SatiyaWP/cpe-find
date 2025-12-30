package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"text/tabwriter"
	"time"
)

const (
	apiBaseURL     = "https://services.nvd.nist.gov/rest/json/cpes/2.0"
	requestTimeout = 10 * time.Second
	defaultLimit   = 50
)

// API response structures
type apiResponse struct {
	TotalResults int       `json:"totalResults"`
	Products     []product `json:"products"`
}

type product struct {
	CPE cpeDetail `json:"cpe"`
}

type cpeDetail struct {
	Deprecated bool   `json:"deprecated"`
	CPEName    string `json:"cpeName"`
	CPENameId  string `json:"cpeNameId"`
}

// Output structure for JSON format
type cpeOutput struct {
	Deprecated bool   `json:"deprecated"`
	CPEName    string `json:"cpeName"`
	CPENameId  string `json:"cpeNameId"`
}

func main() {
	os.Exit(run())
}

func run() int {
	cfg, err := parseConfig()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}

	ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
	defer cancel()

	products, err := fetchCPEs(ctx, cfg.name, cfg.version)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}

	if len(products) == 0 {
		handleNoResults(cfg.output)
		return 0
	}

	if cfg.limit > 0 && cfg.limit < len(products) {
		products = products[:cfg.limit]
	}

	if err := display(products, cfg.output); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}

	return 0
}

type config struct {
	name    string
	version string
	limit   int
	output  string
}

func parseConfig() (*config, error) {
	limit := flag.Int("limit", defaultLimit, "maximum number of results")
	output := flag.String("output", "table", "output format (table|json)")
	flag.Usage = usage
	flag.Parse()

	args := flag.Args()
	if len(args) < 2 {
		return nil, fmt.Errorf("missing required arguments: name and version")
	}

	if *output != "table" && *output != "json" {
		return nil, fmt.Errorf("invalid output format: %q (must be table or json)", *output)
	}

	if *limit < 0 {
		return nil, fmt.Errorf("limit must be non-negative")
	}

	return &config{
		name:    args[0],
		version: args[1],
		limit:   *limit,
		output:  *output,
	}, nil
}

func usage() {
	fmt.Fprintf(os.Stderr, `Usage: %s [options] <name> <version>

Fetch and filter CPE data from the NVD API v2.0

Arguments:
  name       software name (e.g., redis)
  version    software version (e.g., 8.0.0)

Options:
  -limit int
        maximum number of results (default %d)
  -output string
        output format: table or json (default "table")

Examples:
  %s redis 8.0.0
  %s -output json redis 8.0.0
  %s -limit 10 -output json apache 2.4.51
`,
		os.Args[0],
		defaultLimit,
		os.Args[0],
		os.Args[0],
		os.Args[0],
	)
}

func fetchCPEs(ctx context.Context, name, version string) ([]product, error) {
	query := url.Values{}
	query.Set("keywordSearch", fmt.Sprintf("%s %s", name, version))

	endpoint := fmt.Sprintf("%s?%s", apiBaseURL, query.Encode())

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	client := &http.Client{Timeout: requestTimeout}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetching data: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return nil, fmt.Errorf("API error (status %d): %s", resp.StatusCode, body)
	}

	var result apiResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("parsing response: %w", err)
	}

	return result.Products, nil
}

func handleNoResults(outputFormat string) {
	if outputFormat == "json" {
		fmt.Println("[]")
	} else {
		fmt.Fprintln(os.Stderr, "No results found")
	}
}

func display(products []product, format string) error {
	if format == "json" {
		return displayJSON(products)
	}
	return displayTable(products)
}

func displayTable(products []product) error {
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	defer w.Flush()

	fmt.Fprintln(w, "DEPRECATED\tCPE NAME\tID")
	fmt.Fprintln(w, "----------\t--------\t--")

	for _, p := range products {
		fmt.Fprintf(w, "%t\t%s\t%s\n",
			p.CPE.Deprecated,
			p.CPE.CPEName,
			p.CPE.CPENameId,
		)
	}

	return nil
}

func displayJSON(products []product) error {
	output := make([]cpeOutput, len(products))
	for i, p := range products {
		output[i] = cpeOutput{
			Deprecated: p.CPE.Deprecated,
			CPEName:    p.CPE.CPEName,
			CPENameId:  p.CPE.CPENameId,
		}
	}

	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(output)
}
