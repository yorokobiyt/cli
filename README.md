# \# Yoro CLI

# 

# A cross-platform developer toolkit built with Go.

# 

# \## Features

# 

# \- \*\*Project Inspector:\*\* Detect languages, frameworks and project manifests.

# \- \*\*Environment Manager:\*\* Compare and validate environment files.

# \- \*\*API Client:\*\* Send HTTP requests and inspect responses.

# \- \*\*Dependency Inspector:\*\* List project dependencies.

# \- \*\*Git Inspector:\*\* Summarize Git repository information.

# \- \*\*Configuration Validator:\*\* Validate and format JSON, YAML and TOML files.

# 

# \## Installation

# 

# Download the latest binary from \[GitHub Releases](https://github.com/yorokobiyt/cli/releases).

# 

# \## Usage

# 

# ```bash

# yoro inspect .

# yoro env check

# yoro config validate config.yaml

# yoro request GET https://example.com

# yoro deps list

# yoro git summary

# ```

# 

# Run `yoro --help` for all available commands.

# 

# \## Development

# 

# ```bash

# git clone https://github.com/yorokobiyt/cli.git

# cd cli

# go mod tidy

# go build -o yoro .

# ```

# 

# \## License

# 

# MIT License. See \[LICENSE](LICENSE).

