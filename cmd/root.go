package cmd

import (
	"os"

	"github.com/spf13/cobra"
	"lazydig.com/dig"
	"lazydig.com/verify"
)

var rootCmd = &cobra.Command{
	Use:   "lazydig",
	Short: "A DNS toolkit for lookups, audits, and verification",
	Long: `lazydig is a command-line DNS toolkit that makes it easy to
inspect, audit, and verify DNS records for any domain.
Use it to perform detailed DNS lookups across common record types,
audit DNS configurations for potential issues, and verify that
records are set up correctly.
`,
}

func Execute() {
	// Initiate
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	// Lookupcmd
	rootCmd.AddCommand(dig.LookupCmd())
	rootCmd.AddCommand(verify.VerifyCmd())
}
