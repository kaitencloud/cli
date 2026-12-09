package cmd

import (
	"fmt"
	"strings"

	"github.com/kaitencloud/cli/internal/output"
	"github.com/kaitencloud/sdk-go"
	"github.com/spf13/cobra"
)

func newEntitlementsCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "entitlements",
		Short: "Manage entitlements",
		Args:  cobra.NoArgs,
		RunE:  runHelp,
	}

	cmd.AddCommand(newEntitlementsListCommand())
	cmd.AddCommand(newEntitlementsGetCommand())
	cmd.AddCommand(newEntitlementsCreateCommand())
	cmd.AddCommand(newEntitlementsUpdateCommand())
	cmd.AddCommand(newEntitlementsDeleteCommand())

	return cmd
}

func newEntitlementsListCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List entitlements",
		Long: `List entitlements. LIMIT SCOPE says what a NUMBER entitlement's limit applies to:
INSTANCE, one counter per instance, or RESOURCE, one counter per resource of an
instance. SOURCES lists what a combined entitlement sums, as <entitlement-slug>=<weight>,
the form --source takes.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, _, err := newClient(cmd)
			if err != nil {
				return err
			}
			ctx, cancel := commandContext(cmd)
			defer cancel()
			items, err := client.Entitlements.List(ctx)
			if err != nil {
				return err
			}
			rows := make([][]string, 0, len(items))
			for _, item := range items {
				rows = append(rows, []string{
					item.Name, deref(item.Slug), string(deref(item.Type)), string(deref(item.LimitScope)), formatSources(item.Sources),
				})
			}
			return writeStructured(cmd, output.FormatTable, items, output.Table{
				Columns: []string{"NAME", "SLUG", "TYPE", "LIMIT SCOPE", "SOURCES"},
				Rows:    rows,
			})
		},
	}
}

func newEntitlementsGetCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "get <entitlement-slug>",
		Short: "Get an entitlement",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, _, err := newClient(cmd)
			if err != nil {
				return err
			}
			ctx, cancel := commandContext(cmd)
			defer cancel()
			item, err := client.Entitlements.Get(ctx, args[0])
			if err != nil {
				return err
			}
			return writeStructured(cmd, output.FormatYAML, item, output.Table{})
		},
	}
}

func newEntitlementsCreateCommand() *cobra.Command {
	var file, payload string
	var inline entitlementInputFlags
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create an entitlement from --file, --payload, or inline flags",
		Long: `Create an entitlement from --file, --payload, or inline flags.

A combined entitlement's usage is the weighted sum of the usage of other entitlements,
its sources: give each with --source, at least two. It is shown, never enforced: each
source is still reported, granted and limited on its own, and the combined entitlement
takes no usage report and no License grant. Its sources are NUMBER entitlements
aggregated by SUM or COUNT that count per instance and share one reset window, which
the combined entitlement takes.

--limit-scope RESOURCE makes a NUMBER entitlement count per resource: one counter per
resource of an instance (a project, a site), each measured against the same limit.
Usage is then reported with --resource-key. The limit scope and whether an entitlement
is combined are set once, at creation.`,
		Args: cobra.NoArgs,
		Example: `  # Research credits: one scrape is worth 0.4 credit, one crawl a whole one
  kaiten entitlements create --name "Research credits" --slug research-credits \
    --type NUMBER --aggregation-method SUM \
    --source scrape-credits=0.4 --source crawl-credits

  # Seats counted per workspace, each workspace against the same limit
  kaiten entitlements create --name "Seats per workspace" --slug seats-per-workspace \
    --type NUMBER --aggregation-method SUM --limit-scope RESOURCE`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			inputValue, err := resolveInput(file, payload, inline.changed(cmd), inline.build(cmd))
			if err != nil {
				return err
			}
			client, _, err := newClient(cmd)
			if err != nil {
				return err
			}
			ctx, cancel := commandContext(cmd)
			defer cancel()
			item, err := client.Entitlements.Create(ctx, inputValue)
			if err != nil {
				return err
			}
			return writeStructured(cmd, output.FormatYAML, item, output.Table{})
		},
	}
	addInputSourceFlags(cmd, &file, &payload, "entitlement")
	inline.register(cmd)
	inline.registerSlug(cmd)
	inline.registerLimitScope(cmd)
	return cmd
}

func newEntitlementsUpdateCommand() *cobra.Command {
	var file, payload string
	var inline entitlementInputFlags
	cmd := &cobra.Command{
		Use:   "update <entitlement-slug>",
		Short: "Update an entitlement from --file, --payload, or inline flags",
		Long: "Update an entitlement. The API replaces an entitlement with what it is sent: a field\n" +
			"left out is reset, and a periodic entitlement's reset period and anchor have to be sent\n" +
			"back as they are. Inline flags change only the fields they name: the command reads the\n" +
			"entitlement first and sends every other field back unchanged, a combined entitlement's\n" +
			"sources included. --source replaces the sources and weights as a whole, which re-values\n" +
			"the usage every instance reads, the current window included. --file and --payload are\n" +
			"sent as written, so they carry every field the entitlement keeps, a combined\n" +
			"entitlement's sources too: the API refuses an update of one without them.",
		Args: cobra.ExactArgs(1),
		Example: `  kaiten entitlements update monthly-orders --warning-threshold-percent 80
  kaiten entitlements update menu-items --description "Dishes on the menu" --display-order 1
  kaiten entitlements update locations --icon ""
  kaiten entitlements update research-credits --source scrape-credits=0.5 --source crawl-credits`,
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, cancel := commandContext(cmd)
			defer cancel()

			// The client is built on first use, so that a usage error -- no input
			// source, or two -- is reported before a configuration one.
			var client *sdk.Client
			connect := func() (*sdk.Client, error) {
				if client == nil {
					built, _, err := newClient(cmd)
					if err != nil {
						return nil, err
					}
					client = built
				}
				return client, nil
			}

			inputValue, err := resolveInput(file, payload, inline.changed(cmd), func() (sdk.EntitlementInput, error) {
				connected, err := connect()
				if err != nil {
					return sdk.EntitlementInput{}, err
				}
				current, err := connected.Entitlements.Get(ctx, args[0])
				if err != nil {
					return sdk.EntitlementInput{}, err
				}
				return inline.applyTo(cmd, current)
			})
			if err != nil {
				return err
			}
			connected, err := connect()
			if err != nil {
				return err
			}
			if err := connected.Entitlements.Update(ctx, args[0], inputValue); err != nil {
				return err
			}
			return writeMessage(cmd, "Entitlement updated")
		},
	}
	addInputSourceFlags(cmd, &file, &payload, "entitlement")
	inline.register(cmd)
	return cmd
}

func newEntitlementsDeleteCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "delete <entitlement-slug>",
		Short: "Delete an entitlement",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, _, err := newClient(cmd)
			if err != nil {
				return err
			}
			if err := confirmDestructive(cmd, "delete", fmt.Sprintf("entitlement %q", args[0])); err != nil {
				return err
			}
			ctx, cancel := commandContext(cmd)
			defer cancel()
			if err := client.Entitlements.Delete(ctx, args[0]); err != nil {
				return err
			}
			return writeMessage(cmd, "Entitlement deleted")
		},
	}
	addConfirmFlag(cmd)
	return cmd
}

// entitlementInputFlags is the inline form of an entitlement payload, shared by create and
// update. The type flag is stored as kind because type is a Go keyword.
type entitlementInputFlags struct {
	name                    string
	description             string
	kind                    string
	aggregationMethod       string
	groupSlugs              []string
	slug                    string
	resetPeriod             string
	resetAnchor             string
	warningThresholdPercent int32
	icon                    string
	unitSingular            string
	unitPlural              string
	saleUnitSingular        string
	saleUnitPlural          string
	saleUnitFactor          float64
	userFacing              bool
	displayOrder            int32
	sources                 []string
	limitScope              string
}

// optionalFlags are the inline flags of the optional fields, the ones build and applyTo both
// set only when the invocation names them.
var optionalFlags = []string{
	"reset-period", "reset-anchor", "warning-threshold-percent",
	"icon", "unit-singular", "unit-plural", "sale-unit-singular", "sale-unit-plural", "sale-unit-factor",
	"user-facing", "display-order", "source",
}

func (f *entitlementInputFlags) register(cmd *cobra.Command) {
	cmd.Flags().StringVar(&f.name, "name", "", "Entitlement name")
	cmd.Flags().StringVar(&f.description, "description", "", "Entitlement description")
	cmd.Flags().StringVar(&f.kind, "type", "", "Entitlement type")
	cmd.Flags().StringVar(&f.aggregationMethod, "aggregation-method", "", "Entitlement aggregation method")
	cmd.Flags().StringArrayVar(&f.groupSlugs, "group-slug", nil, "Entitlement group slug, repeat for multiple values")
	cmd.Flags().StringVar(&f.resetPeriod, "reset-period", "",
		"How often a NUMBER entitlement's usage resets: HOUR, DAY, WEEK, MONTH or YEAR (set once, never changed)")
	cmd.Flags().StringVar(&f.resetAnchor, "reset-anchor", "",
		"What the reset windows align on: CALENDAR (the default) or LICENSE_START (set once, never changed)")
	cmd.Flags().Int32Var(&f.warningThresholdPercent, "warning-threshold-percent", 0,
		"Share of a grant's value, 0 to 100, at which usage raises an early warning; 0 disables it")
	cmd.Flags().StringVar(&f.icon, "icon", "", `Icon token such as "lucide:rocket"; an empty value removes it`)
	cmd.Flags().StringVar(&f.unitSingular, "unit-singular", "", "Base unit label, singular; an empty value removes it")
	cmd.Flags().StringVar(&f.unitPlural, "unit-plural", "", "Base unit label, plural; an empty value removes it")
	cmd.Flags().StringVar(&f.saleUnitSingular, "sale-unit-singular", "", "Sale unit label, singular; an empty value removes it")
	cmd.Flags().StringVar(&f.saleUnitPlural, "sale-unit-plural", "", "Sale unit label, plural; an empty value removes it")
	cmd.Flags().Float64Var(&f.saleUnitFactor, "sale-unit-factor", 0, "Base units in one sale unit")
	cmd.Flags().BoolVar(&f.userFacing, "user-facing", false, "Show the entitlement in customer-facing components")
	cmd.Flags().Int32Var(&f.displayOrder, "display-order", 0, "Sort order in customer-facing components, ascending")
	cmd.Flags().StringArrayVar(&f.sources, "source", nil,
		"A source of a combined entitlement, as <entitlement-slug> or <entitlement-slug>=<weight>, the weight an exact "+
			"decimal (1 when left out); repeat it, or separate sources with commas. Makes the entitlement combined; on update, "+
			"replaces every source")
}

// registerLimitScope adds --limit-scope to create only. The API sets an entitlement's
// limit scope once: its update accepts the stored one back and refuses any other.
func (f *entitlementInputFlags) registerLimitScope(cmd *cobra.Command) {
	cmd.Flags().StringVar(&f.limitScope, "limit-scope", "",
		"What a NUMBER entitlement's limit applies to: INSTANCE (the default) or RESOURCE, one counter per resource (set once, never changed)")
}

// registerSlug adds --slug to create only. The API never renames an entitlement:
// its update accepts the slug already in the path and refuses any other, so the
// flag could only restate the argument or be refused.
func (f *entitlementInputFlags) registerSlug(cmd *cobra.Command) {
	cmd.Flags().StringVar(&f.slug, "slug", "", "Entitlement slug")
}

func (f *entitlementInputFlags) changed(cmd *cobra.Command) bool {
	return anyFlagChanged(cmd, append([]string{"name", "description", "type", "aggregation-method", "group-slug", "slug", "limit-scope"},
		optionalFlags...)...)
}

func (f *entitlementInputFlags) build(cmd *cobra.Command) func() (sdk.EntitlementInput, error) {
	return func() (sdk.EntitlementInput, error) {
		if err := requiredInlineString(f.name, "name"); err != nil {
			return sdk.EntitlementInput{}, err
		}

		input := sdk.EntitlementInput{
			Name:              f.name,
			Description:       optionalString(cmd, "description", f.description),
			Type:              optionalEnum[sdk.EntitlementType](cmd, "type", f.kind),
			AggregationMethod: optionalEnum[sdk.EntitlementAggregationMethod](cmd, "aggregation-method", f.aggregationMethod),
			GroupSlugs:        f.groupSlugs,
			Slug:              optionalString(cmd, "slug", f.slug),
			LimitScope:        optionalEnum[sdk.EntitlementLimitScope](cmd, "limit-scope", f.limitScope),
		}
		if err := f.setSources(cmd, &input); err != nil {
			return sdk.EntitlementInput{}, err
		}
		f.setOptional(cmd, &input)
		return input, nil
	}
}

// applyTo is the update counterpart of build: the entitlement as it stands, with only the
// fields the invocation names changed. The API replaces an entitlement with what it is sent,
// resetting a field left out and refusing an update that drops a periodic entitlement's
// window, so every field the operator did not mention is sent back as it was read. Groups
// are the exception: left out, they stay as they are. A combined entitlement's sources are
// sent back too, since the API refuses an update of one without them, and so are its usage
// source and limit scope, which the API accepts unchanged.
func (f *entitlementInputFlags) applyTo(cmd *cobra.Command, current sdk.Entitlement) (sdk.EntitlementInput, error) {
	input := sdk.EntitlementInput{
		Name:                    current.Name,
		Description:             current.Description,
		Type:                    current.Type,
		AggregationMethod:       current.AggregationMethod,
		ResetPeriod:             current.ResetPeriod,
		ResetAnchor:             current.ResetAnchor,
		WarningThresholdPercent: current.WarningThresholdPercent,
		Icon:                    current.Icon,
		UnitSingular:            current.UnitSingular,
		UnitPlural:              current.UnitPlural,
		SaleUnitSingular:        current.SaleUnitSingular,
		SaleUnitPlural:          current.SaleUnitPlural,
		SaleUnitFactor:          current.SaleUnitFactor,
		UserFacing:              current.UserFacing,
		DisplayOrder:            current.DisplayOrder,
		UsageSource:             current.UsageSource,
		LimitScope:              current.LimitScope,
	}
	if current.Sources != nil {
		input.Sources = *current.Sources
	}

	if flagChanged(cmd, "name") {
		input.Name = f.name
	}
	if flagChanged(cmd, "description") {
		input.Description = &f.description
	}
	if flagChanged(cmd, "type") {
		input.Type = optionalEnum[sdk.EntitlementType](cmd, "type", f.kind)
	}
	if flagChanged(cmd, "aggregation-method") {
		input.AggregationMethod = optionalEnum[sdk.EntitlementAggregationMethod](cmd, "aggregation-method", f.aggregationMethod)
	}
	if flagChanged(cmd, "group-slug") {
		input.GroupSlugs = f.groupSlugs
	}
	if flagChanged(cmd, "source") {
		// A combined entitlement takes its window from its sources, and the API
		// refuses the stored one once the sources move to another: new sources go
		// without it, unless the invocation names one.
		input.ResetPeriod, input.ResetAnchor = nil, nil
	}
	if err := f.setSources(cmd, &input); err != nil {
		return sdk.EntitlementInput{}, err
	}
	f.setOptional(cmd, &input)

	return input, nil
}

// setSources writes the sources --source names onto input, and marks the entitlement
// combined, which having sources means. A source the invocation names twice is a usage
// error: the API would refuse it, and which weight was meant cannot be told.
func (f *entitlementInputFlags) setSources(cmd *cobra.Command, input *sdk.EntitlementInput) error {
	if !flagChanged(cmd, "source") {
		return nil
	}
	sources, err := parseSources(f.sources)
	if err != nil {
		return err
	}
	combined := sdk.UsageSourceCombined
	input.UsageSource = &combined
	input.Sources = sources
	return nil
}

// parseSources reads --source values, each <entitlement-slug> or <entitlement-slug>=<weight>.
// The weight is sent as written, an exact decimal the API checks: no float conversion
// rounds 0.1 on the way. A source without a weight is sent without one, which is 1.
func parseSources(values []string) ([]sdk.EntitlementSource, error) {
	// Each --source may list several, comma-separated, as the SOURCES column prints them.
	var split []string
	for _, value := range values {
		split = append(split, strings.Split(value, ",")...)
	}
	values = split

	sources := make([]sdk.EntitlementSource, 0, len(values))
	seen := make(map[string]bool, len(values))
	for _, value := range values {
		slug, weight, hasWeight := strings.Cut(value, "=")
		slug, weight = strings.TrimSpace(slug), strings.TrimSpace(weight)
		if slug == "" {
			return nil, errUsagef("--source %q names no entitlement: use <entitlement-slug> or <entitlement-slug>=<weight>", value)
		}
		if hasWeight && weight == "" {
			return nil, errUsagef("--source %q has an empty weight: give one, or leave out '=' for a weight of 1", value)
		}
		if seen[slug] {
			return nil, errUsagef("--source names %q twice: give each source once", slug)
		}
		seen[slug] = true

		source := sdk.EntitlementSource{EntitlementSlug: slug}
		if hasWeight {
			source.Weight = &weight
		}
		sources = append(sources, source)
	}
	return sources, nil
}

// formatSources renders a combined entitlement's sources the way --source takes them,
// <entitlement-slug>=<weight>, so a table cell can be read back into a command line.
func formatSources(sources *[]sdk.EntitlementSource) string {
	if sources == nil {
		return ""
	}
	parts := make([]string, 0, len(*sources))
	for _, source := range *sources {
		part := source.EntitlementSlug
		if source.Weight != nil {
			part += "=" + *source.Weight
		}
		parts = append(parts, part)
	}
	return strings.Join(parts, ",")
}

// setOptional writes onto input the optional fields the invocation names, for create and
// update alike. An empty label or icon removes it: the field is left out of the request,
// which is how the API is told it has no value.
func (f *entitlementInputFlags) setOptional(cmd *cobra.Command, input *sdk.EntitlementInput) {
	label := func(flag, value string, field **string) {
		if !flagChanged(cmd, flag) {
			return
		}
		if value == "" {
			*field = nil
			return
		}
		*field = &value
	}
	label("icon", f.icon, &input.Icon)
	label("unit-singular", f.unitSingular, &input.UnitSingular)
	label("unit-plural", f.unitPlural, &input.UnitPlural)
	label("sale-unit-singular", f.saleUnitSingular, &input.SaleUnitSingular)
	label("sale-unit-plural", f.saleUnitPlural, &input.SaleUnitPlural)

	if flagChanged(cmd, "reset-period") {
		input.ResetPeriod = optionalEnum[sdk.EntitlementResetPeriod](cmd, "reset-period", f.resetPeriod)
	}
	if flagChanged(cmd, "reset-anchor") {
		input.ResetAnchor = optionalEnum[sdk.EntitlementResetAnchor](cmd, "reset-anchor", f.resetAnchor)
	}
	if flagChanged(cmd, "warning-threshold-percent") {
		input.WarningThresholdPercent = &f.warningThresholdPercent
	}
	if flagChanged(cmd, "sale-unit-factor") {
		input.SaleUnitFactor = &f.saleUnitFactor
	}
	if flagChanged(cmd, "user-facing") {
		input.UserFacing = &f.userFacing
	}
	if flagChanged(cmd, "display-order") {
		input.DisplayOrder = &f.displayOrder
	}
}
