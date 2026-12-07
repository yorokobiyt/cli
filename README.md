# Yoro CLI

> [!WARNING]
> **macOS support is not yet available.**
>
> The macOS version is currently awaiting compatibility testing.
> 
A cross-platform developer toolkit built with Go, designed to simplify common development tasks.

## Features

| Feature | Description |
|---|---|
| **Project Inspector** | Detect project languages, frameworks, manifests and structure. |
| **Environment Manager** | Compare environment files and validate required variables. |
| **API Client** | Send HTTP requests and inspect responses. |
| **Dependency Inspector** | Inspect project dependencies and versions. |
| **Git Inspector** | View repository status and summary information. |
| **Configuration Validator** | Validate and format JSON, YAML and TOML files. |

## Installation

Download the latest pre-built binary from [GitHub Releases](https://github.com/yorokobiyt/cli/releases).

You can also build Yoro CLI from source. See [Development](#development).

## Usage

```bash
# Inspect a project
yoro inspect .

# Check environment files
yoro env check

# Validate a configuration file
yoro config validate config.yaml

# Send an HTTP request
yoro request GET https://example.com

# List project dependencies
yoro deps list

# View Git repository information
yoro git summary
```

For a complete list of commands and options:

```bash
yoro --help
```

## Development

**Requirements:** Go and Git.

Clone the repository:

```bash
git clone https://github.com/yorokobiyt/cli.git
cd cli
```

Download dependencies and build:

```bash
go mod tidy
go build -o yoro .
```

Run tests:

```bash
go test ./...
```

## License

Yoro CLI is licensed under the [MIT License](LICENSE).
