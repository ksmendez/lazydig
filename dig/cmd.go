package dig

import (
	"fmt"

	"github.com/spf13/cobra"
)

var resolverFlag string

type lookupOut struct {
	result *Result
	err    error
}

type whoisOut struct {
	fields []WhoIsField
	err    error
}

var lookupCmd = &cobra.Command{
	Use:          "lookup",
	SilenceUsage: true,
	Short:        "Look up DNS records for a domain",
	Long:         `Perform DNS lookups across common record types (A, AAAA, MX, NS, TXT, CNAME, and more) for a given domain. Optionally specify a custom resolver to query against.`,
	Args: func(cmd *cobra.Command, args []string) error {
		if len(args) == 0 {
			return fmt.Errorf("Please provide a domain\n\nUsage: lazydig lookup <domain>\n\n")
		}

		if len(args) > 1 {
			return fmt.Errorf("Expected one domain, received %d\n\nUsage: lazydig lookup <domain>\n\n", len(args))
		}

		return nil
	},
	Run: func(cmd *cobra.Command, args []string) {

		lookupCh := make(chan lookupOut, 1)
		whoisCh := make(chan whoisOut, 1)

		go func() {

			lookupResult, lookupErr := Lookup(args[0], resolverFlag)
			lookupCh <- lookupOut{
				result: lookupResult,
				err:    lookupErr,
			}

		}()

		go func() {

			fields, whoIsErr := WhoIs(args[0])
			whoisCh <- whoisOut{
				fields: fields,
				err:    whoIsErr,
			}

		}()

		lookupRes := <-lookupCh
		whoisRes := <-whoisCh

		if lookupRes.err != nil {

			fmt.Println("Error:", lookupRes.err)
			return
		}

		if whoisRes.err != nil {

			fmt.Println("Error:", whoisRes.err)
			FormatResult(lookupRes.result, nil)
			return
		}

		FormatResult(lookupRes.result, whoisRes.fields)
	},
}

func init() {
	// Current flags
	lookupCmd.Flags().StringVarP(&resolverFlag, "resolver", "r", "", "Custom DNS resolver to query against")
}

func LookupCmd() *cobra.Command {
	return lookupCmd
}
