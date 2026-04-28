package verify

import (
	"fmt"

	"github.com/spf13/cobra"
)

var resolverFlag string

var verifyCmd = &cobra.Command{
	Use:          "verify",
	SilenceUsage: true,
	Short:        "Verify an ACM DNS validation record",
	Long:         `Verify that an AWS Certificate Manager (ACM) DNS validation CNAME record has been correctly propagated. Provide the ACM record name to check if the expected CNAME is resolvable. Optionally specify a custom resolver to query against.`,
	Args: func(cmd *cobra.Command, args []string) error {
		if len(args) == 0 {
			return fmt.Errorf("Please provide an ACM record name \n\nUsage: lazydig verify <ACM record name>\n\n")
		}

		if len(args) > 1 {
			return fmt.Errorf("Expected one ACM record name, received %d\n\nUsage: lazydig verify <ACM record name>\n\n", len(args))
		}

		return nil
	},
	Run: func(cmd *cobra.Command, args []string) {
		verifyResult, verifyResolver, verifyErr := Verify(args[0], resolverFlag)

		if verifyErr != nil {
			FormatVerifyError(args[0], verifyResolver, verifyErr)
			return
		}

		FormatVerifyResult(args[0], verifyResolver, verifyResult)
	},
}

func init() {
	// Current flags
	verifyCmd.Flags().StringVarP(&resolverFlag, "resolver", "r", "", "Custom DNS resolver to query against")
}

func VerifyCmd() *cobra.Command {
	return verifyCmd
}
