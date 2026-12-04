package cmd

import (
	"net/http"
	"testing"
)

const releaseCreated = `{"version":"1.2.0","slug":"1-2-0","componentIds":[]}`

// TestReleasesCreateSendsTheReleaseNote pins the release's notes to the create body, from
// --payload and from the inline flag alike. A release is immutable, so a note the CLI drops
// here cannot be added afterwards.
func TestReleasesCreateSendsTheReleaseNote(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{
			name: "from --payload",
			args: []string{"--payload", `{"version":"1.2.0","releaseNote":"## Fixed\n\n- the thing"}`},
		},
		{
			name: "from --release-note",
			args: []string{"--version", "1.2.0", "--release-note", "## Fixed\n\n- the thing"},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			api := givenRoutes(t, map[string]route{
				"POST /releases": {status: http.StatusCreated, body: releaseCreated},
			})
			givenIsolatedConfig(t)

			runSuccessfully(t, append([]string{"--base-url", api.URL, "releases", "create"}, test.args...)...)

			calls := api.calls()
			expectCalls(t, calls, "POST /releases")
			if got := calls[0].body["releaseNote"]; got != "## Fixed\n\n- the thing" {
				t.Fatalf("releaseNote = %#v, want the note as given", got)
			}
		})
	}
}

// TestReleasesCreateOmitsAnUnsetReleaseNote keeps releaseNote out of the body when nobody
// set it, so a create still works against a Kaiten that predates the field.
func TestReleasesCreateOmitsAnUnsetReleaseNote(t *testing.T) {
	api := givenRoutes(t, map[string]route{
		"POST /releases": {status: http.StatusCreated, body: releaseCreated},
	})
	givenIsolatedConfig(t)

	runSuccessfully(t, "--base-url", api.URL, "releases", "create", "--version", "1.2.0")

	calls := api.calls()
	expectCalls(t, calls, "POST /releases")
	if got, ok := calls[0].body["releaseNote"]; ok {
		t.Fatalf("releaseNote = %#v, want it absent", got)
	}
}
