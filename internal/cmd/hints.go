package cmd

import (
	"errors"
	"fmt"
	"strings"

	"github.com/kaitencloud/sdk-go"
)

// refusalHints says, per refusal the SDK names with a sentinel, what it means for the
// person at the terminal and what to do next. The API's own message stays in the line,
// in parentheses, and the error stays wrapped, so the exit code does not change.
var refusalHints = []struct {
	sentinel error
	hint     string
}{
	{
		sdk.ErrEntitlementIsCombined,
		"the entitlement is combined: its usage is the weighted sum of its sources', so it takes no usage report, " +
			"history, License grant, price, boost or exception of its own; act on its sources instead " +
			"(`kaiten entitlements get` lists them)",
	},
	{
		sdk.ErrNotPerResource,
		"the entitlement counts per instance, so it has no resource counters: read, report and list its usage without --resource-key",
	},
	{
		sdk.ErrResourceKeyRequired,
		"the entitlement counts per resource: name the resource with --resource-key",
	},
	{
		sdk.ErrResourceKeyNotAllowed,
		"the entitlement counts per instance: report without --resource-key",
	},
	{
		sdk.ErrResourceLimitReached,
		"the instance already holds as many resources of this entitlement as Kaiten allows: delete the counters of " +
			"resources that no longer exist (`kaiten instances usage resources delete`), then report again",
	},
	{
		sdk.ErrInvalidResourceKey,
		"a resource key must be 1 to 128 characters of letters, digits, '.', '_', ':' and '-', and neither '.' nor '..'",
	},
	{
		sdk.ErrCellsToDecide,
		"the License version still has entitlements marked to decide, and is not published while it does: grant each " +
			"one (`kaiten licenses entitlements associate`), which clears its mark, then publish again",
	},
}

// hintedError puts a plain explanation in front of an error, and keeps the error itself
// for errors.Is, errors.As and the exit code. explainError writes the hints of the
// refusals below, and explainAIError those of the AI operations.
type hintedError struct {
	hint string
	err  error
}

func (e *hintedError) Error() string { return e.hint + " (" + e.err.Error() + ")" }

func (e *hintedError) Unwrap() error { return e.err }

// explainError returns err with the hint of the refusal it is, or err unchanged when no
// hint applies. Execute prints what it returns.
func explainError(err error) error {
	if err == nil {
		return nil
	}
	var hinted *hintedError
	if errors.As(err, &hinted) {
		return err
	}
	for _, entry := range refusalHints {
		if !errors.Is(err, entry.sentinel) {
			continue
		}
		hint := entry.hint
		if entry.sentinel == sdk.ErrCellsToDecide {
			if slugs := problemValues(err, "entitlement"); len(slugs) > 0 {
				hint = fmt.Sprintf("the License version still has entitlements marked to decide (%s), and is not published "+
					"while it does: grant each one (`kaiten licenses entitlements associate`), which clears its mark, then "+
					"publish again", strings.Join(slugs, ", "))
			}
		}
		return &hintedError{hint: hint, err: err}
	}
	return err
}

// problemValues returns the text values of the problem's error details at location.
func problemValues(err error, location string) []string {
	var apiErr *sdk.Error
	if !errors.As(err, &apiErr) || apiErr.Problem == nil || apiErr.Problem.Errors == nil {
		return nil
	}
	var values []string
	for _, detail := range *apiErr.Problem.Errors {
		if value, ok := detail.Value.(string); ok && detail.Location != nil && *detail.Location == location {
			values = append(values, value)
		}
	}
	return values
}
