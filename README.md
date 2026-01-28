# gcp-whoami

> Show your GCP identity - like `aws sts get-caller-identity` but for Google Cloud Platform

A simple CLI tool to quickly display your current GCP authentication context, including active account, project, impersonation status, and environment settings.

## Features

- 🔍 **Quick Identity Check** - See who you're authenticated as
- 🎭 **Impersonation Detection** - Identify active service account impersonation
- ✅ **Verification** - Verify impersonation actually works
- 🎨 **Beautiful Output** - Color-coded, easy-to-read terminal output
- 📊 **JSON Support** - Machine-readable output for scripting
- ⚡ **Fast** - Lightweight and quick to execute

## Installation

### Homebrew

```bash
brew tap murarisumit/tap
brew install gcp-whoami
```

### Manual Installation

```bash
# Clone the repository
git clone https://github.com/murarisumit/gcp-whoami.git
cd gcp-whoami

# Build and install
make build
sudo mv gcp-whoami /usr/local/bin/
```

### From Source

```bash
go install github.com/murarisumit/gcp-whoami@latest
```

## Usage

### Basic Usage

```bash
# Show current identity
gcp-whoami
```

**Example Output:**
```
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
GCP Identity
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
✓ User:          user@example.com
✓ Project:       my-gcp-project
! Impersonating: None
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
```

### With Impersonation Verification

```bash
# Verify that service account impersonation works
gcp-whoami --verify
gcp-whoami -v
```

**Example Output:**
```
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
GCP Identity
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
✓ User:          user@example.com
✓ Project:       my-gcp-project
✓ Impersonating: sa@my-project.iam.gserviceaccount.com
  └─ ✓ Verified
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
```

### JSON Output

```bash
# Get JSON output for scripting
gcp-whoami --json
gcp-whoami -j
```

**Example Output:**
```json
{
  "account": "user@example.com",
  "project": "my-gcp-project",
  "impersonation": {
    "service_account": "",
    "from_environment": ""
  },
  "environment": {
    "quota_project": "",
    "profile": ""
  }
}
```

### Other Options

```bash
# Show version
gcp-whoami --version

# Combine flags
gcp-whoami --json --verify
```

## Command-Line Flags

| Flag | Short | Description |
|------|-------|-------------|
| `--verify` | `-v` | Verify that impersonation works by attempting to get an access token |
| `--json` | `-j` | Output identity information as JSON |
| `--no-color` | | Disable colored output (useful for CI/CD) |
| `--quiet` | `-q` | Suppress decorative output (borders and tips) |
| `--version` | | Display the version number |

## What It Shows

### Account Information
- **User**: The currently authenticated gcloud user account
- **Project**: The active GCP project from gcloud config

### Impersonation Detection
The tool checks for service account impersonation from two sources:
1. `gcloud config get auth/impersonate_service_account`
2. `GOOGLE_IMPERSONATE_SERVICE_ACCOUNT` environment variable

### Environment Variables
- **Quota Project**: `GOOGLE_CLOUD_QUOTA_PROJECT`
- **Profile**: `GCP_PROFILE`

## Use Cases

### Quick Context Switch Verification
```bash
# After switching projects
gcloud config set project new-project
gcp-whoami
```

### CI/CD Debugging
```bash
# In your CI/CD pipeline
gcp-whoami --json > identity.json
```

### Impersonation Troubleshooting
```bash
# Set up impersonation
gcloud config set auth/impersonate_service_account sa@project.iam.gserviceaccount.com

# Verify it works
gcp-whoami --verify
```

### Shell Prompt Integration
Add to your `.bashrc` or `.zshrc`:
```bash
# Show GCP project in prompt
export PS1='[$(gcp-whoami -j | jq -r .project)] $ '
```

## Requirements

- `gcloud` CLI must be installed and configured
- Go 1.21+ (for building from source)

## Development

```bash
# Build
make build

# Install locally
make install

# Run tests
make test

# Clean build artifacts
make clean

# Cross-compile for multiple platforms
make build-all
```

## Why This Tool?

When working with GCP, especially with multiple projects and service account impersonation, it's easy to lose track of your current authentication context. This tool provides an instant, clear view of:

- **Who** you're authenticated as
- **What** project is active
- **Whether** you're impersonating a service account
- **If** that impersonation is actually working

Similar to how AWS users rely on `aws sts get-caller-identity`, this tool serves the same purpose for GCP.

## Comparison with Alternatives

### vs `gcloud config list`
- ✅ More focused output
- ✅ Prettier formatting
- ✅ Shows environment variables
- ✅ Can verify impersonation

### vs `gcloud auth list`
- ✅ Shows active project
- ✅ Shows impersonation status
- ✅ JSON output option

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## License

MIT License - see [LICENSE](LICENSE) file for details

## Author

Sumit Murari ([@murarisumit](https://github.com/murarisumit))

## Acknowledgments

Inspired by AWS's `aws sts get-caller-identity` command.
