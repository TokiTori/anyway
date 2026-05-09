# anyway

A versatile CLI tool for unified access to multiple storage sources (S3, local filesystem, etc.) with consistent operations like list, read, write, and delete.

## Overview

`anyway` provides a unified interface to interact with different storage backends. You can use the same commands across all configured sources.

## Features

- **Multiple Storage Backends**: Support for S3, local filesystem, and extensible architecture for additional sources
- **Consistent CLI**: Same commands work across all configured sources
- **Configuration-based**: Define sources in a YAML config file
- **Core Operations**: List, read, write, and delete files/objects
- **Path Navigation**: Browse directory structures with optional path filtering

## Installation

### From Source

Prerequisites: Go 1.24 or later

```bash
git clone https://github.com/TokiTori/anyway.git
cd anyway
go build -o anyway
./anyway --help
```

### From GitHub Releases

Download pre-built binaries from [GitHub Releases](https://github.com/TokiTori/anyway/releases):

```bash
# Replace VERSION with the actual release version (e.g., v0.1.0)
VERSION=v0.1.0

# Linux
wget https://github.com/TokiTori/anyway/releases/download/${VERSION}/anyway-linux-amd64
chmod +x anyway-linux-amd64
./anyway-linux-amd64 --help

# macOS
wget https://github.com/TokiTori/anyway/releases/download/${VERSION}/anyway-darwin-amd64
chmod +x anyway-darwin-amd64
./anyway-darwin-amd64 --help

# Windows
# Download: anyway.exe from GitHub Releases page
# Or use PowerShell: 
# Invoke-WebRequest -URI "https://github.com/TokiTori/anyway/releases/download/${VERSION}/anyway.exe" -OutFile "anyway.exe"
```

### Add to PATH

Move the binary to a location in your PATH for easy access:

```bash
# Linux/macOS
sudo mv anyway /usr/local/bin/

# Verify installation
anyway --help
```

## Configuration

Configure your sources in `config.yaml`:

```yaml
sources:
  my_s3_bucket:
    type: s3
    endpoint: https://s3.eu-west-1.amazonaws.com
    region: eu-west-1
    access_key_id: ACCESS_KEY_ID
    secret_access_key: SECRET_ACCESS_KEY
    buckets: ["bucket1", "bucket2"]
  
  local_storage:
    type: file
```

## Usage

### List available sources

```bash
./anyway sources
```

### List files in a source

```bash
./anyway list <source_name>:<path>
```

- `<source_name>`: Name of the source (required)
- `<path>`: Path to list (required)

Example:
```bash
./anyway list my_s3_bucket:/documents
```

### Read a file

```bash
./anyway read <source_name>:<path>
```

- `<source_name>`: Name of the source (required)
- `<path>`: Path to the file (required)

Example:
```bash
./anyway read my_s3_bucket:/documents/semag.exe
```

### Write a file

```bash
./anyway write <source_name>:<file_path>
```

- `<source_name>`: Name of the source (required)
- `<path>`: Path to the file (required)

Example:
```bash
./anyway write my_s3_bucket:/documents/readme.md "TODO"
```

### Delete a file

```bash
./anyway delete <source_name>:<file_path>
```

- `<source_name>`: Name of the source (required)
- `<path>`: Path to the file (required)

### Global Options

- `--config`: Path to configuration file (default: `config.yaml`)

## Project Structure

```
anyway/
├── cmd/             # CLI commands (list, read, write, delete, sources)
├── internal/
│   ├── config/      # Configuration loading
│   └── sources/     # Storage backend implementations
│       ├── file/    # Local filesystem backend
│       ├── s3/      # AWS S3 backend
│       └── source/  # Common source interface
├── main.go          # Entry point
└── go.mod           # Go module definition
```

## Architecture

The project follows a modular architecture:

- **Commands Layer** (`cmd/`): CLI interface using Cobra framework
- **Config Layer** (`internal/config/`): YAML-based configuration management
- **Source Interface** (`internal/sources/source/`): Abstract interface for storage backends
- **Implementations** (`internal/sources/file/`, `internal/sources/s3/`): Concrete backend implementations

## Dependencies

- [Cobra](https://github.com/spf13/cobra): CLI framework
- [AWS SDK v2](https://github.com/aws/aws-sdk-go-v2): S3 support
- [YAML v3](https://gopkg.in/yaml.v3): Configuration parsing

## Development

### Adding a New Source Type

1. Create a new package under `internal/sources/<type>/`
2. Implement the `source.Source` interface
3. Register the source in the config parsing logic
4. Add configuration examples to documentation

### Testing

Run the CLI with different sources:

```bash
./anyway list local_storage:/
./anyway list my_s3_bucket:/
```
