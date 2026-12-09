package cmd

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"sync"
	"testing"
)

// periodicEntitlementBody is monthly-orders as the API reads it back: a NUMBER entitlement
// with a monthly window, a warning threshold, its presentation and a sale unit -- every field
// an update built from scratch would reset, or, for the window, be refused for omitting.
const periodicEntitlementBody = `{
  "id": "ent_1", "name": "Monthly Orders", "slug": "monthly-orders",
  "description": "Orders a restaurant can process per month.",
  "type": "NUMBER", "aggregationMethod": "SUM",
  "resetPeriod": "MONTH", "resetAnchor": "CALENDAR", "warningThresholdPercent": 80,
  "icon": "lucide:shopping-cart", "unitSingular": "order", "unitPlural": "orders",
  "saleUnitSingular": "pack", "saleUnitPlural": "packs", "saleUnitFactor": 10,
  "userFacing": true, "displayOrder": 2,
  "entitlementGroups": [{"id": "grp_1", "name": "Restaurant Operations", "slug": "restaurant-operations"}]
}`

// TestEntitlementsUpdateKeepsWhatItDoesNotChange pins the read-modify-write behind inline
// update flags. The API replaces an entitlement with what it is sent, so an update that
// named only --description used to reset the threshold, the presentation and the sale unit,
// and to be refused outright on a periodic entitlement, whose window it did not send back.
// The command now reads the entitlement first: the body it sends is what it read, with the
// named fields changed, and no groupSlugs -- left out, the groups stay as they are.
func TestEntitlementsUpdateKeepsWhatItDoesNotChange(t *testing.T) {
	api := givenRoutes(t, map[string]route{
		"GET /entitlements/monthly-orders": {status: http.StatusOK, body: periodicEntitlementBody},
		"PUT /entitlements/monthly-orders": {status: http.StatusNoContent},
	})
	givenIsolatedConfig(t)

	runSuccessfully(t, "--base-url", api.URL, "entitlements", "update", "monthly-orders",
		"--description", "Orders a restaurant can take per month.", "--warning-threshold-percent", "90")

	expectCalls(t, api.calls(), "GET /entitlements/monthly-orders", "PUT /entitlements/monthly-orders")
	expectBody(t, api.calls()[1].body, map[string]any{
		"name":                    "Monthly Orders",
		"description":             "Orders a restaurant can take per month.",
		"type":                    "NUMBER",
		"aggregationMethod":       "SUM",
		"resetPeriod":             "MONTH",
		"resetAnchor":             "CALENDAR",
		"warningThresholdPercent": float64(90),
		"icon":                    "lucide:shopping-cart",
		"unitSingular":            "order",
		"unitPlural":              "orders",
		"saleUnitSingular":        "pack",
		"saleUnitPlural":          "packs",
		"saleUnitFactor":          float64(10),
		"userFacing":              true,
		"displayOrder":            float64(2),
	})
}

// TestEntitlementsUpdateRemovesALabelGivenEmpty pins how a label is removed inline: an empty
// value leaves the field out of the request, which the API reads as no value.
func TestEntitlementsUpdateRemovesALabelGivenEmpty(t *testing.T) {
	api := givenRoutes(t, map[string]route{
		"GET /entitlements/monthly-orders": {status: http.StatusOK, body: periodicEntitlementBody},
		"PUT /entitlements/monthly-orders": {status: http.StatusNoContent},
	})
	givenIsolatedConfig(t)

	runSuccessfully(t, "--base-url", api.URL, "entitlements", "update", "monthly-orders", "--icon", "")

	body := api.calls()[1].body
	if _, ok := body["icon"]; ok {
		t.Fatalf("request body = %v, want no icon", body)
	}
	if body["unitPlural"] != "orders" {
		t.Fatalf("request body = %v, want the unit labels kept", body)
	}
}

// TestEntitlementsUpdateSendsAPayloadAsWritten keeps --payload a full replacement: it is the
// body the operator wrote, sent without reading the entitlement first.
func TestEntitlementsUpdateSendsAPayloadAsWritten(t *testing.T) {
	api := givenRoutes(t, map[string]route{
		"PUT /entitlements/menu-items": {status: http.StatusNoContent},
	})
	givenIsolatedConfig(t)

	runSuccessfully(t, "--base-url", api.URL, "entitlements", "update", "menu-items",
		"--payload", `{"name": "Menu Items", "warningThresholdPercent": 80}`)

	expectCalls(t, api.calls(), "PUT /entitlements/menu-items")
	expectBody(t, api.calls()[0].body, map[string]any{
		"name":                    "Menu Items",
		"description":             nil,
		"warningThresholdPercent": float64(80),
	})
}

// TestEntitlementsCreateSendsTheWindowThresholdAndPresentation pins the inline flags of the
// fields the API accepts on create beyond the name, type and aggregation.
func TestEntitlementsCreateSendsTheWindowThresholdAndPresentation(t *testing.T) {
	api := givenRoutes(t, map[string]route{
		"POST /entitlements": {status: http.StatusCreated, body: periodicEntitlementBody},
	})
	givenIsolatedConfig(t)

	runSuccessfully(t, "--base-url", api.URL, "entitlements", "create",
		"--name", "Monthly Orders", "--slug", "monthly-orders", "--type", "NUMBER", "--aggregation-method", "SUM",
		"--reset-period", "MONTH", "--reset-anchor", "CALENDAR", "--warning-threshold-percent", "80",
		"--icon", "lucide:shopping-cart", "--unit-singular", "order", "--unit-plural", "orders",
		"--user-facing", "--display-order", "2")

	expectBody(t, api.calls()[0].body, map[string]any{
		"name":                    "Monthly Orders",
		"description":             nil,
		"slug":                    "monthly-orders",
		"type":                    "NUMBER",
		"aggregationMethod":       "SUM",
		"resetPeriod":             "MONTH",
		"resetAnchor":             "CALENDAR",
		"warningThresholdPercent": float64(80),
		"icon":                    "lucide:shopping-cart",
		"unitSingular":            "order",
		"unitPlural":              "orders",
		"userFacing":              true,
		"displayOrder":            float64(2),
	})
}

// route is one canned answer of the fake API.
type route struct {
	status int
	body   string
}

// routedAPI is a fake API that answers each "METHOD path" with its route and records every
// call, in order, with its query and its decoded body.
type routedAPI struct {
	*httptest.Server

	mu       sync.Mutex
	recorded []recordedCall
}

type recordedCall struct {
	call  string
	query url.Values
	body  map[string]any
}

func (a *routedAPI) calls() []recordedCall {
	a.mu.Lock()
	defer a.mu.Unlock()
	return append([]recordedCall(nil), a.recorded...)
}

func givenRoutes(t *testing.T, routes map[string]route) *routedAPI {
	t.Helper()

	api := &routedAPI{}
	api.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		call := r.Method + " " + r.URL.Path
		raw, _ := io.ReadAll(r.Body)
		var body map[string]any
		if len(raw) > 0 {
			if err := json.Unmarshal(raw, &body); err != nil {
				t.Errorf("%s: undecodable body %q: %v", call, raw, err)
			}
		}
		api.mu.Lock()
		api.recorded = append(api.recorded, recordedCall{call: call, query: r.URL.Query(), body: body})
		api.mu.Unlock()

		answer, ok := routes[call]
		if !ok {
			t.Errorf("unexpected request %s", call)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		if answer.body == "" {
			w.WriteHeader(answer.status)
			return
		}
		writeTestJSON(w, answer.status, answer.body)
	}))
	t.Cleanup(api.Close)

	return api
}

func expectCalls(t *testing.T, got []recordedCall, want ...string) {
	t.Helper()

	names := make([]string, len(got))
	for i, call := range got {
		names[i] = call.call
	}
	if !reflect.DeepEqual(names, want) {
		t.Fatalf("calls = %v, want %v", names, want)
	}
}

func expectBody(t *testing.T, got, want map[string]any) {
	t.Helper()

	if !reflect.DeepEqual(got, want) {
		gotJSON, _ := json.Marshal(got)
		wantJSON, _ := json.Marshal(want)
		t.Fatalf("request body = %s, want %s", gotJSON, wantJSON)
	}
}

// combinedEntitlementBody is research-credits as the API reads it back: a combined
// entitlement whose usage is the weighted sum of two sources, with the window it takes
// from them.
const combinedEntitlementBody = `{
  "id": "ent_2", "name": "Research credits", "slug": "research-credits", "description": null,
  "type": "NUMBER", "aggregationMethod": "SUM", "usageSource": "COMBINED_USAGE", "limitScope": "INSTANCE",
  "resetPeriod": "MONTH", "resetAnchor": "CALENDAR",
  "sources": [{"entitlementSlug": "scrape-credits", "weight": "0.4"}, {"entitlementSlug": "crawl-credits", "weight": "1"}]
}`

// TestEntitlementsCreateCombinedFromSourceFlags pins how --source reads: one flag per
// source, <entitlement-slug>=<weight>, the weight sent as the exact decimal written and
// left out when the flag gives none. Naming a source makes the entitlement combined.
func TestEntitlementsCreateCombinedFromSourceFlags(t *testing.T) {
	api := givenRoutes(t, map[string]route{
		"POST /entitlements": {status: http.StatusCreated, body: combinedEntitlementBody},
	})
	givenIsolatedConfig(t)

	runSuccessfully(t, "--base-url", api.URL, "entitlements", "create",
		"--name", "Research credits", "--slug", "research-credits", "--type", "NUMBER", "--aggregation-method", "SUM",
		"--source", "scrape-credits=0.4", "--source", "crawl-credits")

	expectBody(t, api.calls()[0].body, map[string]any{
		"name":              "Research credits",
		"description":       nil,
		"slug":              "research-credits",
		"type":              "NUMBER",
		"aggregationMethod": "SUM",
		"usageSource":       "COMBINED_USAGE",
		"sources": []any{
			map[string]any{"entitlementSlug": "scrape-credits", "weight": "0.4"},
			map[string]any{"entitlementSlug": "crawl-credits"},
		},
	})
}

func TestEntitlementsCreatePerResource(t *testing.T) {
	api := givenRoutes(t, map[string]route{
		"POST /entitlements": {status: http.StatusCreated, body: `{"name": "Seats per workspace", "limitScope": "RESOURCE"}`},
	})
	givenIsolatedConfig(t)

	out := runSuccessfully(t, "--base-url", api.URL, "entitlements", "create",
		"--name", "Seats per workspace", "--type", "NUMBER", "--limit-scope", "RESOURCE")

	expectBody(t, api.calls()[0].body, map[string]any{
		"name":        "Seats per workspace",
		"description": nil,
		"type":        "NUMBER",
		"limitScope":  "RESOURCE",
	})
	expectOutputContains(t, out, "limitScope: RESOURCE")
}

// TestEntitlementsSourceFlagMistakesSendNothing pins the --source values the CLI refuses
// itself, as usage errors, before any request.
func TestEntitlementsSourceFlagMistakesSendNothing(t *testing.T) {
	for name, sources := range map[string][]string{
		"a source named twice": {"scrape-credits=0.4", "scrape-credits=1"},
		"an empty weight":      {"scrape-credits=", "crawl-credits"},
		"no entitlement":       {"=0.4", "crawl-credits"},
	} {
		t.Run(name, func(t *testing.T) {
			api := givenRoutes(t, map[string]route{})
			givenIsolatedConfig(t)

			args := []string{"--base-url", api.URL, "entitlements", "create", "--name", "Research credits"}
			for _, source := range sources {
				args = append(args, "--source", source)
			}
			code, err := executeForExitCode(t, args...)
			if code != exitUsage || err == nil || !strings.Contains(err.Error(), "--source") {
				t.Fatalf("exit %d, error %v; want a usage error naming --source", code, err)
			}
			if len(api.calls()) != 0 {
				t.Fatalf("calls = %d, want none", len(api.calls()))
			}
		})
	}
}

// TestEntitlementsUpdateKeepsACombinedEntitlementsSources pins the read-modify-write for a
// combined entitlement: the API refuses an update of one without its sources, so an inline
// update that names none sends back what it read, with its usage source and limit scope.
func TestEntitlementsUpdateKeepsACombinedEntitlementsSources(t *testing.T) {
	api := givenRoutes(t, map[string]route{
		"GET /entitlements/research-credits": {status: http.StatusOK, body: combinedEntitlementBody},
		"PUT /entitlements/research-credits": {status: http.StatusNoContent},
	})
	givenIsolatedConfig(t)

	runSuccessfully(t, "--base-url", api.URL, "entitlements", "update", "research-credits", "--description", "Research, in credits")

	expectBody(t, api.calls()[1].body, map[string]any{
		"name":              "Research credits",
		"description":       "Research, in credits",
		"type":              "NUMBER",
		"aggregationMethod": "SUM",
		"usageSource":       "COMBINED_USAGE",
		"limitScope":        "INSTANCE",
		"resetPeriod":       "MONTH",
		"resetAnchor":       "CALENDAR",
		"sources": []any{
			map[string]any{"entitlementSlug": "scrape-credits", "weight": "0.4"},
			map[string]any{"entitlementSlug": "crawl-credits", "weight": "1"},
		},
	})
}

// TestEntitlementsUpdateReplacesTheSources pins --source on update: it replaces the sources
// as a whole, and leaves the window out, which the combined entitlement takes from its new
// sources and the API would refuse once they move to another.
func TestEntitlementsUpdateReplacesTheSources(t *testing.T) {
	api := givenRoutes(t, map[string]route{
		"GET /entitlements/research-credits": {status: http.StatusOK, body: combinedEntitlementBody},
		"PUT /entitlements/research-credits": {status: http.StatusNoContent},
	})
	givenIsolatedConfig(t)

	runSuccessfully(t, "--base-url", api.URL, "entitlements", "update", "research-credits",
		"--source", "scrape-credits=0.5", "--source", "extract-credits=2")

	expectBody(t, api.calls()[1].body, map[string]any{
		"name":              "Research credits",
		"description":       nil,
		"type":              "NUMBER",
		"aggregationMethod": "SUM",
		"usageSource":       "COMBINED_USAGE",
		"limitScope":        "INSTANCE",
		"sources": []any{
			map[string]any{"entitlementSlug": "scrape-credits", "weight": "0.5"},
			map[string]any{"entitlementSlug": "extract-credits", "weight": "2"},
		},
	})
}

// TestEntitlementsCombinedRoundTripsThroughAFile pins that a combined entitlement printed
// with --output json can be written back with --file: its sources, usage source and limit
// scope reach the request as they were read.
func TestEntitlementsCombinedRoundTripsThroughAFile(t *testing.T) {
	api := givenRoutes(t, map[string]route{
		"GET /entitlements/research-credits": {status: http.StatusOK, body: combinedEntitlementBody},
		"PUT /entitlements/research-credits": {status: http.StatusNoContent},
	})
	givenIsolatedConfig(t)

	printed := runSuccessfully(t, "--base-url", api.URL, "--output", "json", "entitlements", "get", "research-credits")
	file := givenInputFile(t, "research-credits.json", printed)
	runSuccessfully(t, "--base-url", api.URL, "entitlements", "update", "research-credits", "--file", file)

	body := api.calls()[1].body
	if body["usageSource"] != "COMBINED_USAGE" || body["limitScope"] != "INSTANCE" {
		t.Fatalf("request body = %v, want the usage source and limit scope read", body)
	}
	if !reflect.DeepEqual(body["sources"], []any{
		map[string]any{"entitlementSlug": "scrape-credits", "weight": "0.4"},
		map[string]any{"entitlementSlug": "crawl-credits", "weight": "1"},
	}) {
		t.Fatalf("request sources = %v, want the sources read", body["sources"])
	}
}

func TestEntitlementsListShowsLimitScopeAndSources(t *testing.T) {
	api := givenRoutes(t, map[string]route{
		"GET /entitlements": {status: http.StatusOK, body: `{"items": [` + combinedEntitlementBody + `,
			{"name": "Seats per workspace", "slug": "seats-per-workspace", "type": "NUMBER", "limitScope": "RESOURCE", "description": null}], "hasMore": false}`},
	})
	givenIsolatedConfig(t)

	out := runSuccessfully(t, "--base-url", api.URL, "entitlements", "list")

	for _, want := range []string{"LIMIT SCOPE", "SOURCES", "scrape-credits=0.4,crawl-credits=1", "RESOURCE"} {
		expectOutputContains(t, out, want)
	}
}

// TestLimitScopeIsOfferedOnCreateOnly mirrors --slug: the API sets the limit scope once.
func TestLimitScopeIsOfferedOnCreateOnly(t *testing.T) {
	root := NewRootCommand()
	for path, want := range map[string]bool{"entitlements create": true, "entitlements update": false} {
		cmd, _, err := root.Find(strings.Split(path, " "))
		if err != nil {
			t.Fatalf("Find(%q) error = %v", path, err)
		}
		if got := cmd.Flags().Lookup("limit-scope") != nil; got != want {
			t.Errorf("%q offers --limit-scope = %t, want %t", path, got, want)
		}
	}
}
