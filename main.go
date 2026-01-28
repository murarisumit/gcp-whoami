// main.go
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

const version = "0.0.2"

type Identity struct {
	Account       string        `json:"account"`
	Project       string        `json:"project"`
	Impersonation Impersonation `json:"impersonation"`
	Environment   Environment   `json:"environment"`
	Verified      *bool         `json:"verified,omitempty"`
}

type Impersonation struct {
	ServiceAccount  string `json:"service_account"`
	FromEnvironment string `json:"from_environment"`
}

type Environment struct {
	QuotaProject string `json:"quota_project"`
	Profile      string `json:"profile"`
}

func main() {
	verify := flag.Bool("verify", false, "Verify impersonation works")
	verifyShort := flag.Bool("v", false, "Verify impersonation works (short)")
	jsonOutput := flag.Bool("json", false, "Output as JSON")
	jsonShort := flag.Bool("j", false, "Output as JSON (short)")
	noColor := flag.Bool("no-color", false, "Disable colored output")
	quiet := flag.Bool("quiet", false, "Suppress non-essential output")
	quietShort := flag.Bool("q", false, "Suppress non-essential output (short)")
	showVersion := flag.Bool("version", false, "Show version")
	flag.Parse()

	if *showVersion {
		fmt.Printf("gcp-whoami version %s\n", version)
		os.Exit(0)
	}

	// Check if gcloud is installed
	if !isGCloudInstalled() {
		fmt.Fprintf(os.Stderr, "Error: gcloud CLI is not installed or not in PATH\n")
		fmt.Fprintf(os.Stderr, "Please install it from: https://cloud.google.com/sdk/docs/install\n")
		os.Exit(1)
	}

	doVerify := *verify || *verifyShort
	doJSON := *jsonOutput || *jsonShort
	doQuiet := *quiet || *quietShort

	identity := getIdentity(doVerify)

	if doJSON {
		outputJSON(identity)
	} else {
		outputHuman(identity, *noColor, doQuiet)
	}
}

func getIdentity(verify bool) Identity {
	identity := Identity{
		Account: getGCloudConfig("account"),
		Project: getGCloudConfig("project"),
		Impersonation: Impersonation{
			ServiceAccount:  getGCloudConfig("auth/impersonate_service_account"),
			FromEnvironment: os.Getenv("GOOGLE_IMPERSONATE_SERVICE_ACCOUNT"),
		},
		Environment: Environment{
			QuotaProject: os.Getenv("GOOGLE_CLOUD_QUOTA_PROJECT"),
			Profile:      os.Getenv("GCP_PROFILE"),
		},
	}

	if verify {
		sa := identity.Impersonation.ServiceAccount
		if sa == "" {
			sa = identity.Impersonation.FromEnvironment
		}
		if sa != "" {
			verified := verifyImpersonation(sa)
			identity.Verified = &verified
		}
	}

	return identity
}

func getGCloudConfig(key string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "gcloud", "config", "get", key)
	output, err := cmd.Output()
	if err != nil {
		// Return empty string if config key doesn't exist or command fails
		return ""
	}
	return strings.TrimSpace(string(output))
}

func isGCloudInstalled() bool {
	_, err := exec.LookPath("gcloud")
	return err == nil
}

func verifyImpersonation(serviceAccount string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "gcloud", "auth", "print-access-token",
		"--impersonate-service-account="+serviceAccount)
	cmd.Stderr = nil
	err := cmd.Run()
	return err == nil
}

func outputJSON(identity Identity) {
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(identity); err != nil {
		fmt.Fprintf(os.Stderr, "Error encoding JSON: %v\n", err)
		os.Exit(1)
	}
}

func outputHuman(identity Identity, noColor bool, quiet bool) {
	const (
		colorReset  = "\033[0m"
		colorGreen  = "\033[32m"
		colorYellow = "\033[33m"
		colorBlue   = "\033[34m"
		colorCyan   = "\033[36m"
	)

	// Disable colors if requested or not a TTY
	reset := colorReset
	green := colorGreen
	yellow := colorYellow
	blue := colorBlue
	cyan := colorCyan

	if noColor || !isTerminal() {
		reset = ""
		green = ""
		yellow = ""
		blue = ""
		cyan = ""
	}

	if !quiet {
		fmt.Printf("%s━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━%s\n", blue, reset)
		fmt.Printf("%sGCP Identity%s\n", cyan, reset)
		fmt.Printf("%s━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━%s\n", blue, reset)
	}

	// User
	if identity.Account != "" {
		fmt.Printf("%s✓%s User:          %s\n", green, reset, identity.Account)
	} else {
		fmt.Printf("%s✗%s User:          %sNot authenticated%s\n", yellow, reset, yellow, reset)
	}

	// Project
	if identity.Project != "" {
		fmt.Printf("%s✓%s Project:       %s\n", green, reset, identity.Project)
	} else {
		fmt.Printf("%s!%s Project:       %sNot set%s\n", yellow, reset, yellow, reset)
	}

	// Impersonation
	sa := identity.Impersonation.ServiceAccount
	envSA := identity.Impersonation.FromEnvironment

	if sa != "" {
		fmt.Printf("%s✓%s Impersonating: %s\n", green, reset, sa)
		if identity.Verified != nil {
			if *identity.Verified {
				fmt.Printf("  %s└─ ✓ Verified%s\n", green, reset)
			} else {
				fmt.Printf("  %s└─ ✗ Failed%s\n", yellow, reset)
			}
		}
	} else if envSA != "" {
		fmt.Printf("%s✓%s Impersonating: %s %s(from env)%s\n", green, reset, envSA, yellow, reset)
		if identity.Verified != nil {
			if *identity.Verified {
				fmt.Printf("  %s└─ ✓ Verified%s\n", green, reset)
			} else {
				fmt.Printf("  %s└─ ✗ Failed%s\n", yellow, reset)
			}
		}
	} else {
		fmt.Printf("%s!%s Impersonating: %sNone%s\n", yellow, reset, yellow, reset)
	}

	// Profile
	if identity.Environment.Profile != "" {
		fmt.Printf("%s✓%s Profile:       %s\n", green, reset, identity.Environment.Profile)
	}

	if !quiet {
		fmt.Printf("%s━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━%s\n", blue, reset)

		if identity.Account == "" {
			fmt.Printf("\n%sTip: Run 'gcloud auth login' to authenticate%s\n", yellow, reset)
		}
	}
}

func isTerminal() bool {
	fileInfo, err := os.Stdout.Stat()
	if err != nil {
		return false
	}
	return (fileInfo.Mode() & os.ModeCharDevice) != 0
}
