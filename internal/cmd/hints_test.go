package cmd

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/kaitencloud/sdk-go"
)

// givenRefusal serves one problem for every request.
func givenRefusal(t *testing.T, status int, code, detail string) *httptest.Server {
	t.Helper()
	givenIsolatedConfig(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/problem+json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(`{"title":"` + http.StatusText(status) + `","status":` + jsonInt(status) + `,"code":"` + code + `","detail":"` + detail + `"}`))
	}))
	t.Cleanup(server.Close)
	return server
}

// TestRefusalsOfCombinedAndPerResourceEntitlementsAreExplained pins the line printed for
// each refusal Kaiten answers about the two kinds of entitlement: what it means and what
// to do, with the API's own message kept, and the exit code of the refusal unchanged.
func TestRefusalsOfCombinedAndPerResourceEntitlementsAreExplained(t *testing.T) {
	for _, tc := range []struct {
		name, code string
		args       []string
		want       string
	}{
		{
			name: "a report on a combined entitlement",
			code: "ReportEntitlementUsageMetric.EntitlementIsCombined",
			args: []string{"instances", "usage", "report", "acme-prod", "research-credits", "--value", "1"},
			want: "the entitlement is combined",
		},
		{
			name: "a License grant of a combined entitlement",
			code: "AssociateEntitlementToLicense.EntitlementIsCombined",
			args: []string{"licenses", "entitlements", "associate", "team-v1", "research-credits", "--number", "10"},
			want: "act on its sources instead",
		},
		{
			name: "a report without a resource on a per-resource entitlement",
			code: "ReportEntitlementUsageMetric.ResourceKeyRequired",
			args: []string{"instances", "usage", "report", "acme-prod", "seats-per-workspace", "--value", "1"},
			want: "name the resource with --resource-key",
		},
		{
			name: "a report with a resource on a per-instance entitlement",
			code: "ReportEntitlementUsageMetric.ResourceKeyNotAllowed",
			args: []string{"instances", "usage", "report", "acme-prod", "seats", "--value", "1", "--resource-key", "workspace:42"},
			want: "report without --resource-key",
		},
		{
			name: "a report past the number of resources",
			code: "ReportEntitlementUsageMetric.ResourceLimitReached",
			args: []string{"instances", "usage", "report", "acme-prod", "seats-per-workspace", "--value", "1", "--resource-key", "workspace:42"},
			want: "kaiten instances usage resources delete",
		},
		{
			name: "the resources of a per-instance entitlement",
			code: "ListEntitlementResources.NotPerResource",
			args: []string{"instances", "usage", "resources", "list", "acme-prod", "seats"},
			want: "the entitlement counts per instance",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := givenRefusal(t, http.StatusUnprocessableEntity, tc.code, "refused")
			_, stderr, code := runCapturingError(t, append([]string{"--base-url", server.URL}, tc.args...)...)
			expectExitCode(t, code, exitRejected)
			if !strings.Contains(stderr, tc.want) || !strings.Contains(stderr, tc.code) {
				t.Errorf("stderr = %q, want %q and the code", stderr, tc.want)
			}
		})
	}
}

func TestAMalformedResourceKeyIsExplained(t *testing.T) {
	server := givenRefusal(t, http.StatusUnprocessableEntity, "unused", "unused")
	_, stderr, code := runCapturingError(t, "--base-url", server.URL, "instances", "usage", "get", "acme-prod", "seats", "--resource-key", "a b")
	expectExitCode(t, code, exitUsage)
	if !strings.Contains(stderr, "a resource key must be 1 to 128 characters") {
		t.Errorf("stderr = %q", stderr)
	}
}

// TestCellsToDecideNamesTheEntitlements pins the refusal to publish a License version
// that still has entitlements marked to decide: the hint names them, from the problem's
// details, and the error stays the API's for errors.Is and the exit code.
func TestCellsToDecideNamesTheEntitlements(t *testing.T) {
	location := "entitlement"
	apiErr := &sdk.Error{
		StatusCode: http.StatusConflict,
		Code:       "PublishLicense.CellsToDecide",
		Problem: &sdk.ErrorModel{Errors: &[]sdk.ErrorDetail{
			{Location: &location, Value: "sso"},
			{Location: &location, Value: "audit-log"},
		}},
	}

	err := explainError(apiErr)
	if !strings.Contains(err.Error(), "marked to decide (sso, audit-log)") || !strings.Contains(err.Error(), "kaiten licenses entitlements associate") {
		t.Errorf("error = %q", err)
	}
	if !errors.Is(err, sdk.ErrCellsToDecide) {
		t.Error("the hint hides the sentinel")
	}
	expectExitCode(t, exitCode(nil, err), exitRejected)
}

func TestExplainErrorLeavesOtherErrorsAlone(t *testing.T) {
	plain := errors.New("plain")
	if got := explainError(plain); got != plain {
		t.Errorf("explainError(plain) = %v", got)
	}
	if explainError(nil) != nil {
		t.Error("explainError(nil) != nil")
	}
}
