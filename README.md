# cpe-find

A lightweight CLI tool to fetch and filter Common Platform Enumeration (CPE) data from the NVD API v2.0.

## Features

- Fetch CPE data by software name and version
- Display results in table or JSON format
- Configurable result limit
- 10-second HTTP timeout with context cancellation
- Uses only Go standard library (no external dependencies)

## Installation

```bash
git clone <repository-url>
cd cpe-find

# Standard build
go build -o cpe-find

# Optimized build (smaller binary)
go build -ldflags="-s -w" -o cpe-find
