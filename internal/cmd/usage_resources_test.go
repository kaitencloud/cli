package cmd

import (
	"encoding/json"
	"net/http"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/kaitencloud/sdk-go"
)

const (
	// resourceUsageBody is workspace 42's own counter of seats-per-workspace.
	resourceUsageBody = `{"entitlementId":"e","entitlementSlug":"seats-per-workspace","licenseId":"l","licenseSlug":"team-v1","source":"license",
		"resourceKey":"workspace:42","value":{"type":"number","value":4,"event_count":4},"limit":{"type":"number","value":5}}`
	// perResourceUsageBody is the entitlement's own usage: its highest counter, with its resources.
	perResourceUsageBody = `{"entitlementId":"e","entitlementSlug":"seats-per-workspace","licenseId":"l","licenseSlug":"team-v1","source":"license",
		"resources":{"count":6,"atLimit":2},"value":{"type":"number","value":5,"event_count":5},"limit":{"type":"number","value":5}}`
	// combinedUsageBody is research-credits: 0.4 x 300 + 1 x 120.
	combinedUsageBody = `{"entitlementId":"c","entitlementSlug":"research-credits","licenseId":"l","licenseSlug":"team-v1","source":"license",
		"sources":[{"entitlementSlug":"scrape-credits","weight":"0.4","usage":300,"limit":1000},{"entitlementSlug":"crawl-credits","weight":"1","usage":120,"limit":-1}],
		"value":{"type":"number","value":240,"event_count":9},"limit":{"type":"number","value":-1}}`
)

func TestUsageReportOnAResource(t *testing.T) {
	server, api := givenUsageAPI(t, func(w http.ResponseWriter, _ *http.Request, _ []byte) {
		writeTestJSON(w, http.StatusOK, resourceUsageBody)
	})

	stdout, _, code := runCapturing(t, "--base-url", server.URL, "instances", "usage", "report",
		"acme-prod", "seats-per-workspace", "--value", "1", "--resource-key", "workspace:42", "--transaction-id", "member-added:7f31")
	expectExitCode(t, code, exitOK)

	request := api.only(t)
	if request.method != http.MethodPost || request.path != "/instances/acme-prod/entitlements/seats-per-workspace/resources/workspace:42/usage" {
		t.Errorf("request = %s %s, want the resource's usage", request.method, request.path)
	}
	if got := request.header.Get("Idempotency-Key"); got != "member-added:7f31" {
		t.Errorf("Idempotency-Key = %q", got)
	}
	expectOutputContains(t, stdout, "resourceKey: workspace:42")
}

// TestUsageReportResourceFlagWinsOverThePayload mirrors --transaction-id: one payload file
// can be replayed for several resources.
func TestUsageReportResourceFlagWinsOverThePayload(t *testing.T) {
	server, api := givenUsageAPI(t, func(w http.ResponseWriter, _ *http.Request, _ []byte) {
		writeTestJSON(w, http.StatusOK, resourceUsageBody)
	})

	_, _, code := runCapturing(t, "--base-url", server.URL, "instances", "usage", "report", "acme-prod", "seats-per-workspace",
		"--payload", `{"value": 1, "behavior": "append", "resourceKey": "workspace:7"}`, "--resource-key", "workspace:42")
	expectExitCode(t, code, exitOK)
	if path := api.only(t).path; !strings.Contains(path, "/resources/workspace:42/") {
		t.Errorf("path = %s, want workspace:42", path)
	}
}

func TestResourceKeyMistakesAreUsageErrorsAndSendNothing(t *testing.T) {
	for name, args := range map[string][]string{
		"report, malformed key": {"report", "acme-prod", "seats", "--value", "1", "--resource-key", "has space"},
		"report, dot-dot":       {"report", "acme-prod", "seats", "--value", "1", "--resource-key", ".."},
		"report, empty key":     {"report", "acme-prod", "seats", "--value", "1", "--resource-key", ""},
		"get, malformed key":    {"get", "acme-prod", "seats", "--resource-key", "a/b"},
		"history, empty key":    {"history", "acme-prod", "seats", "--resource-key", ""},
		"delete, malformed key": {"resources", "delete", "acme-prod", "seats", "has space", "--yes"},
		"organization export":   {"export", "--resource-key", "workspace:42"},
	} {
		t.Run(name, func(t *testing.T) {
			server, api := givenUsageAPI(t, func(w http.ResponseWriter, _ *http.Request, _ []byte) {
				writeTestJSON(w, http.StatusOK, resourceUsageBody)
			})
			_, _, code := runCapturing(t, append([]string{"--base-url", server.URL, "instances", "usage"}, args...)...)
			expectExitCode(t, code, exitUsage)
			if api.count() != 0 {
				t.Errorf("requests = %d, want none", api.count())
			}
		})
	}
}

func TestUsageGetReadsOneResource(t *testing.T) {
	server, api := givenUsageAPI(t, func(w http.ResponseWriter, _ *http.Request, _ []byte) {
		writeTestJSON(w, http.StatusOK, resourceUsageBody)
	})

	stdout, _, code := runCapturing(t, "--base-url", server.URL, "instances", "usage", "get", "acme-prod", "seats-per-workspace",
		"--resource-key", "workspace:42")
	expectExitCode(t, code, exitOK)
	request := api.only(t)
	if request.method != http.MethodGet || request.path != "/instances/acme-prod/entitlements/seats-per-workspace/resources/workspace:42/usage" {
		t.Errorf("request = %s %s", request.method, request.path)
	}
	expectOutputContains(t, stdout, "resourceKey: workspace:42")
}

// TestUsageGetShowsSourcesAndResources pins what the usage of the two kinds of entitlement
// reads as: a combined one's sources, each with its usage, limit and weight, and a per-resource
// one's count of resources and of those at the limit.
func TestUsageGetShowsSourcesAndResources(t *testing.T) {
	for _, tc := range []struct {
		body string
		want []string
	}{
		{combinedUsageBody, []string{"sources:", "entitlementSlug: scrape-credits", `weight: "0.4"`, "usage: 300", "limit: 1000", "limit: -1"}},
		{perResourceUsageBody, []string{"resources:", "count: 6", "atLimit: 2"}},
	} {
		server, _ := givenUsageAPI(t, func(w http.ResponseWriter, _ *http.Request, _ []byte) {
			writeTestJSON(w, http.StatusOK, tc.body)
		})
		stdout, _, code := runCapturing(t, "--base-url", server.URL, "instances", "usage", "get", "acme-prod", "any")
		expectExitCode(t, code, exitOK)
		for _, want := range tc.want {
			expectOutputContains(t, stdout, want)
		}
	}
}

func TestUsageListDetailsCombinedAndPerResource(t *testing.T) {
	server, _ := givenUsageAPI(t, func(w http.ResponseWriter, _ *http.Request, _ []byte) {
		writeTestJSON(w, http.StatusOK, `[`+combinedUsageBody+`,`+perResourceUsageBody+`]`)
	})

	stdout, _, code := runCapturing(t, "--base-url", server.URL, "instances", "usage", "list", "acme-prod")
	expectExitCode(t, code, exitOK)
	for _, want := range []string{
		"DETAIL",
		"sources: scrape-credits 300 x 0.4, crawl-credits 120 x 1",
		"resources: 6, 2 at limit",
	} {
		expectOutputContains(t, stdout, want)
	}
}

func TestUsageResourcesList(t *testing.T) {
	server, api := givenUsageAPI(t, func(w http.ResponseWriter, _ *http.Request, _ []byte) {
		writeTestJSON(w, http.StatusOK, `{"items":[
			{"resourceKey":"workspace:42","value":{"type":"number","value":5,"event_count":5},"currentPeriodStart":"2026-12-01T00:00:00Z","currentPeriodEnd":"2027-01-01T00:00:00Z"},
			{"resourceKey":"workspace:7","value":{"type":"number","value":1250000,"event_count":1}}],"hasMore":false}`)
	})

	stdout, _, code := runCapturing(t, "--base-url", server.URL, "instances", "usage", "resources", "list", "acme-prod", "seats-per-workspace")
	expectExitCode(t, code, exitOK)
	if request := api.only(t); request.path != "/instances/acme-prod/entitlements/seats-per-workspace/resources" {
		t.Errorf("path = %s", request.path)
	}
	for _, want := range []string{"RESOURCE KEY", "VALUE", "PERIOD START", "workspace:42", "2026-12-01T00:00:00Z", "workspace:7", "1250000"} {
		expectOutputContains(t, stdout, want)
	}

	stdout, _, code = runCapturing(t, "--base-url", server.URL, "--output", "json", "instances", "usage", "resources", "list", "acme-prod", "seats-per-workspace")
	expectExitCode(t, code, exitOK)
	var items []map[string]any
	if err := json.Unmarshal([]byte(stdout), &items); err != nil || len(items) != 2 || items[0]["resourceKey"] != "workspace:42" {
		t.Errorf("json = %s (%v)", stdout, err)
	}
}

func TestUsageResourcesDelete(t *testing.T) {
	server, api := givenUsageAPI(t, func(w http.ResponseWriter, _ *http.Request, _ []byte) {
		w.WriteHeader(http.StatusNoContent)
	})

	stdout, _, code := runCapturing(t, "--base-url", server.URL, "instances", "usage", "resources", "delete",
		"acme-prod", "seats-per-workspace", "workspace:42", "--yes")
	expectExitCode(t, code, exitOK)
	request := api.only(t)
	if request.method != http.MethodDelete || request.path != "/instances/acme-prod/entitlements/seats-per-workspace/resources/workspace:42" {
		t.Errorf("request = %s %s", request.method, request.path)
	}
	expectOutputContains(t, stdout, "Resource counter deleted")
}

func TestUsageHistoryOfOneResource(t *testing.T) {
	server, api := givenUsageAPI(t, func(w http.ResponseWriter, _ *http.Request, _ []byte) {
		writeTestJSON(w, http.StatusOK, `{"items":[
			{"reportSeq":3,"reportedAt":"2026-12-05T08:00:00Z","behavior":"append","aggregationMethod":"SUM","reportedValue":"1","valueBefore":"3","valueAfter":"4","delta":"1","overageDelta":"0","eventCountAfter":4,"limitValue":"5","overagePercent":0,"transactionId":null,"resourceKey":"workspace:42","instanceId":"11111111-1111-1111-1111-111111111111","entitlementId":"22222222-2222-2222-2222-222222222222","licenseId":"33333333-3333-3333-3333-333333333333"}]}`)
	})

	stdout, _, code := runCapturing(t, "--base-url", server.URL, "instances", "usage", "history", "acme-prod", "seats-per-workspace",
		"--resource-key", "workspace:42")
	expectExitCode(t, code, exitOK)
	if got := api.only(t).query.Get("resourceKey"); got != "workspace:42" {
		t.Errorf("resourceKey = %q", got)
	}
	header := strings.SplitN(stdout, "\n", 2)[0]
	if !strings.HasPrefix(strings.Join(strings.Fields(header), " "), "SEQ RESOURCE REPORTED AT") {
		t.Errorf("header = %q, want a RESOURCE column after SEQ", header)
	}
	expectOutputContains(t, stdout, "workspace:42")
}

// TestUsageHistoryKeepsItsColumnsWithoutResources pins that the RESOURCE column is only
// there for an entitlement that counts per resource.
func TestUsageHistoryKeepsItsColumnsWithoutResources(t *testing.T) {
	server, _ := givenUsageAPI(t, func(w http.ResponseWriter, _ *http.Request, _ []byte) {
		writeTestJSON(w, http.StatusOK, `{"items":[]}`)
	})
	stdout, _, code := runCapturing(t, "--base-url", server.URL, "instances", "usage", "history", "acme-prod", "tokens")
	expectExitCode(t, code, exitOK)
	if strings.Contains(stdout, "RESOURCE") {
		t.Errorf("stdout = %q, want no RESOURCE column", stdout)
	}
}

func TestUsageExportOfOneResource(t *testing.T) {
	server, api := givenExportAPI(t)

	_, _, code := runCapturing(t, "--base-url", server.URL, "instances", "usage", "export", "acme-prod", "seats-per-workspace",
		"--resource-key", "workspace:42")
	expectExitCode(t, code, exitOK)
	if got := api.only(t).query.Get("resourceKey"); got != "workspace:42" {
		t.Errorf("resourceKey = %q", got)
	}
}

// TestAMalformedResourceKeyIsRefusedBeforeAnyRequest pins the CLI's own check of
// --resource-key: the SDK checks a key it puts in a path, but history and export send
// theirs as a query filter, which would otherwise reach the API.
func TestAMalformedResourceKeyIsRefusedBeforeAnyRequest(t *testing.T) {
	server, api := givenUsageAPI(t, func(w http.ResponseWriter, _ *http.Request, _ []byte) {
		writeTestJSON(w, http.StatusOK, `{"items":[],"hasMore":false}`)
	})

	commands := [][]string{
		{"instances", "usage", "history", "acme-prod", "seats"},
		{"instances", "usage", "export", "acme-prod", "seats", "--output-file", filepath.Join(t.TempDir(), "usage.csv")},
		{"instances", "usage", "get", "acme-prod", "seats"},
		{"instances", "usage", "report", "acme-prod", "seats", "--value", "1"},
	}
	for _, command := range commands {
		for _, key := range []string{"a b", ".", "..", strings.Repeat("x", 129)} {
			args := append([]string{"--base-url", server.URL}, command...)
			_, stderr, code := runCapturingError(t, append(args, "--resource-key", key)...)
			if code != exitUsage || !strings.Contains(stderr, "a resource key must be 1 to 128 characters") {
				t.Errorf("%v --resource-key %q: exit %d, stderr %q; want %d and the key's rule", command[2], key, code, stderr, exitUsage)
			}
		}
	}
	if api.count() != 0 {
		t.Fatalf("requests = %d, want none", api.count())
	}
}

// TestSourcesTakeTheFormTheListPrints pins --source against the SOURCES column: a cell
// pasted as one --source is the same sources as one flag per source.
func TestSourcesTakeTheFormTheListPrints(t *testing.T) {
	one, half := "1", "0.5"
	sources := &[]sdk.EntitlementSource{{EntitlementSlug: "monthly-orders", Weight: &one}, {EntitlementSlug: "monthly-reservations", Weight: &half}}

	pasted, err := parseSources([]string{formatSources(sources)})
	if err != nil {
		t.Fatalf("parseSources(%q) error = %v", formatSources(sources), err)
	}
	repeated, err := parseSources([]string{"monthly-orders=1", "monthly-reservations=0.5"})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(pasted, repeated) || !reflect.DeepEqual(pasted, *sources) {
		t.Errorf("pasted = %+v, repeated = %+v", pasted, repeated)
	}
	if _, err := parseSources([]string{"monthly-orders=1,"}); err == nil {
		t.Error("a trailing comma names no entitlement, and is refused")
	}
}
