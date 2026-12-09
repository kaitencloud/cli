package cmd

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/kaitencloud/cli/internal/output"
	"github.com/kaitencloud/sdk-go"
	"github.com/spf13/cobra"
)

// resourceKeyFlagName narrows a usage command to one resource of an entitlement that
// counts per resource. Every usage command that can be narrowed takes it under this name.
const resourceKeyFlagName = "resource-key"

// addResourceKeyFlag registers --resource-key with a usage line of the command's own.
func addResourceKeyFlag(cmd *cobra.Command, value *string, usage string) {
	cmd.Flags().StringVar(value, resourceKeyFlagName, "",
		usage+": 1 to 128 characters of letters, digits, '.', '_', ':' and '-'")
}

// resourceKeyPattern is the API's grammar for a resource key; "." and ".." match it and
// are refused besides.
var resourceKeyPattern = regexp.MustCompile(`^[A-Za-z0-9._:-]{1,128}$`)

// resourceKeyGiven reports whether the invocation named a resource, and refuses an empty
// one: left empty, the SDK would read it as no resource and act on the entitlement's own
// counter or on every resource, which is not what the operator wrote. A key the API
// would refuse is refused here, before any request: the SDK checks a key it puts in a
// path, but "usage history" and "usage export" send theirs as a query filter.
func resourceKeyGiven(cmd *cobra.Command, value string) (bool, error) {
	if !flagChanged(cmd, resourceKeyFlagName) {
		return false, nil
	}
	if value == "" {
		return false, errUsagef("--%s is empty: name the resource, or leave the flag out", resourceKeyFlagName)
	}
	if !resourceKeyPattern.MatchString(value) || value == "." || value == ".." {
		return false, errUsagef("--%s %q: a resource key must be 1 to 128 characters of letters, digits, '.', '_', ':' and '-', and neither '.' nor '..'",
			resourceKeyFlagName, value)
	}
	return true, nil
}

func newInstancesUsageResourcesCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "resources",
		Short: "List or delete the resource counters of an entitlement that counts per resource",
		Long: `An entitlement created with --limit-scope RESOURCE keeps one counter per resource of
an instance (a project, a site), each measured against the entitlement's limit. A
resource is named by its resource key, the product's own identifier for it, and its
first accepted report creates its counter.

"list" lists an instance's resources of the entitlement and "delete" forgets one.
"kaiten instances usage get --resource-key" reads one resource's counter, and
"usage report", "usage history" and "usage export" take --resource-key too.`,
		Args: cobra.NoArgs,
		RunE: runHelp,
	}
	cmd.AddCommand(newInstancesUsageResourcesListCommand())
	cmd.AddCommand(newInstancesUsageResourcesDeleteCommand())
	return cmd
}

func newInstancesUsageResourcesListCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "list <instance-slug> <entitlement-slug>",
		Short: "List an instance's resources of an entitlement, each with its counter",
		Long: `List the resources of an entitlement that hold a counter on an instance, in resource
key order, each with its counter in its current window: 0 when its last report was in
a window that has since closed. A deleted resource, or one no report created, is not
listed. The limit each counter is measured against is the entitlement's own, which
"kaiten instances usage get" reads with how many resources are at it.`,
		Args:    cobra.ExactArgs(2),
		Example: `  kaiten instances usage resources list acme-prod seats-per-workspace`,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, _, err := newClient(cmd)
			if err != nil {
				return err
			}
			ctx, cancel := commandContext(cmd)
			defer cancel()
			items, err := client.Instances.ListEntitlementResources(ctx, args[0], args[1])
			if err != nil {
				return err
			}
			rows := make([][]string, 0, len(items))
			for _, item := range items {
				rows = append(rows, []string{
					item.ResourceKey,
					formatNumber(item.Value.Value),
					formatTime(item.CurrentPeriodStart),
					formatTime(item.CurrentPeriodEnd),
				})
			}
			return writeStructured(cmd, output.FormatTable, items, output.Table{
				Columns: []string{"RESOURCE KEY", "VALUE", "PERIOD START", "PERIOD END"},
				Rows:    rows,
			})
		},
	}
}

func newInstancesUsageResourcesDeleteCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "delete <instance-slug> <entitlement-slug> <resource-key>",
		Short: "Delete one resource's counter of an entitlement",
		Long: `Delete one resource's counter, once the object it counted for is gone from the
product: the resource no longer counts toward the number of resources the instance
may hold, and the entitlement's usage becomes the highest counter left. Its past
reports stay in the usage history. Deleting a resource that holds no counter succeeds
too, so running the command twice is safe; a later report for the same key starts a
new counter at 0.`,
		Args:    cobra.ExactArgs(3),
		Example: `  kaiten instances usage resources delete acme-prod seats-per-workspace workspace:42 --yes`,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, _, err := newClient(cmd)
			if err != nil {
				return err
			}
			if err := confirmDestructive(cmd, "delete",
				fmt.Sprintf("the counter of resource %q of entitlement %q on instance %q", args[2], args[1], args[0])); err != nil {
				return err
			}
			ctx, cancel := commandContext(cmd)
			defer cancel()
			if err := client.Instances.DeleteEntitlementResource(ctx, args[0], args[1], args[2]); err != nil {
				return err
			}
			return writeMessage(cmd, "Resource counter deleted")
		},
	}
	addConfirmFlag(cmd)
	return cmd
}

// usageDetail is the DETAIL cell of a usage row: the sources of a combined entitlement,
// each as <entitlement-slug> <usage> x <weight>, or the resources of one that counts per
// resource. Any other usage has nothing to add to its value.
func usageDetail(usage sdk.EntitlementUsage) string {
	switch {
	case usage.Sources != nil:
		parts := make([]string, 0, len(*usage.Sources))
		for _, source := range *usage.Sources {
			parts = append(parts, fmt.Sprintf("%s %s x %s", source.EntitlementSlug, formatNumber(source.Usage), source.Weight))
		}
		return "sources: " + strings.Join(parts, ", ")
	case usage.Resources != nil:
		return fmt.Sprintf("resources: %d, %d at limit", usage.Resources.Count, usage.Resources.AtLimit)
	default:
		return ""
	}
}

// formatNumber renders a counter without the exponent %v gives large floats.
func formatNumber(value float64) string {
	return strconv.FormatFloat(value, 'f', -1, 64)
}
