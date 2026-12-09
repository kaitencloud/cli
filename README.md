# Kaiten CLI

[![CI](https://github.com/kaitencloud/cli/actions/workflows/ci.yml/badge.svg)](https://github.com/kaitencloud/cli/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/tag/kaitencloud/cli?label=release)](https://github.com/kaitencloud/cli/releases)
[![Go Report Card](https://goreportcard.com/badge/github.com/kaitencloud/cli)](https://goreportcard.com/report/github.com/kaitencloud/cli)
[![License](https://img.shields.io/badge/license-Apache%202.0-blue.svg)](LICENSE)

`kaiten` is the command-line interface for the [Kaiten](https://kaiten.sh) API. It
manages customers, instances, licenses, entitlements, feature flags, components,
releases and service accounts from a terminal or a script, with table, JSON and YAML
output and exit codes a script can branch on.

- [Installation](#installation)
- [Quick start](#quick-start)
- [Configuration](#configuration)
- [Commands](#commands)
- [Usage](#usage)
- [Exit codes](#exit-codes)
- [Development](#development)
- [Contributing](#contributing)
- [License](#license)

## Installation

Every method below installs the same binary from the
[GitHub release](https://github.com/kaitencloud/cli/releases). Check what you got with
`kaiten version`.

### macOS

```shell
curl -fsSL https://raw.githubusercontent.com/kaitencloud/cli/main/install/install.sh | sh
```

The script verifies the archive against the release's `checksums.txt` and installs into
`/usr/local/bin` (`KAITEN_INSTALL_DIR` changes that).

### Linux

```shell
curl -fsSL https://raw.githubusercontent.com/kaitencloud/cli/main/install/install.sh | sh
```

Or a package for your distribution (replace `amd64` with `arm64` as needed). Each installs
the binary and shell completions:

```shell
# Debian, Ubuntu
curl -fsSLO https://github.com/kaitencloud/cli/releases/latest/download/kaiten_linux_amd64.deb
sudo dpkg -i kaiten_linux_amd64.deb

# Fedora, RHEL, openSUSE
sudo rpm -i https://github.com/kaitencloud/cli/releases/latest/download/kaiten_linux_amd64.rpm

# Alpine
curl -fsSLO https://github.com/kaitencloud/cli/releases/latest/download/kaiten_linux_amd64.apk
sudo apk add --allow-untrusted kaiten_linux_amd64.apk
```

### Windows

```powershell
irm https://raw.githubusercontent.com/kaitencloud/cli/main/install/install.ps1 | iex
```

The script verifies the archive against `checksums.txt`, installs `kaiten.exe` into
`%LOCALAPPDATA%\Programs\kaiten` (no administrator rights needed) and adds it to your
user `PATH`.

### Container

```shell
docker run --rm -e KAITEN_BASE_URL -e KAITEN_AUTH_TOKEN ghcr.io/kaitencloud/cli:latest instances list
```

`ghcr.io/kaitencloud/cli` is tagged `latest` and with each version, built for
`linux/amd64` and `linux/arm64`, and runs as a non-root user. Pass the configuration
through the environment: the image keeps no config file between runs.

### Go

With Go 1.25 or newer:

```shell
go install github.com/kaitencloud/cli/cmd/kaiten@latest
```

### Binaries

Every release attaches `kaiten_<os>_<arch>.tar.gz` (`.zip` on Windows) for Linux, macOS and
Windows on amd64 and arm64, with a `checksums.txt` of SHA-256 sums. Unpack it and put
`kaiten` on your `PATH`.

### A specific version

```shell
curl -fsSL https://raw.githubusercontent.com/kaitencloud/cli/main/install/install.sh | sh -s -- 1.2.3
```

```powershell
& ([scriptblock]::Create((irm https://raw.githubusercontent.com/kaitencloud/cli/main/install/install.ps1))) -Version 1.2.3
```

`go install ...@v1.2.3` and the container tags pin a version directly.

### Shell completion

The Linux packages and the archives ship completions for bash, zsh and fish. Any other
install can generate them from the binary:

```shell
kaiten completion zsh > "${fpath[1]}/_kaiten"
kaiten completion bash > /etc/bash_completion.d/kaiten
kaiten completion fish > ~/.config/fish/completions/kaiten.fish
kaiten completion powershell | Out-String | Invoke-Expression
```

## Quick start

```shell
kaiten config set base-url https://kaiten.example.com/api
kaiten config set auth-token "$KAITEN_TOKEN"
kaiten doctor                      # checks the configuration and reaches the API
kaiten instances list
kaiten instances get acme-production --output json
```

The base URL includes the API's path prefix, and the token is an
organization-scoped Kaiten token. See the [Kaiten documentation](https://docs.kaiten.sh)
for how to obtain one.

## Configuration

Three settings are resolved for every invocation, in this order: flag, environment
variable, config file.

| Setting      | Flag           | Environment variable | Config key   |
| ------------ | -------------- | -------------------- | ------------ |
| API base URL | `--base-url`   | `KAITEN_BASE_URL`    | `base_url`   |
| Bearer token | `--auth-token` | `KAITEN_AUTH_TOKEN`  | `auth_token` |
| Output       | `--output`     | `KAITEN_OUTPUT`      | `output`     |

The config file lives in the user's configuration directory
(`~/.config/kaiten/config.yaml` on Linux, `~/Library/Application Support/kaiten/config.yaml`
on macOS, `%AppData%\kaiten\config.yaml` on Windows) and is written with `0600`
permissions. `kaiten config` manages it:

```shell
kaiten config set output json
kaiten config view
kaiten config unset auth-token
```

`kaiten doctor` shows the base URL and (masked) token the current invocation resolves
to, then lists the instances with them to prove the API is reachable and the token
accepted.

## Commands

| Command                    | Operations                                                                                      |
| -------------------------- | ----------------------------------------------------------------------------------------------- |
| `kaiten customers`         | `list`, `get`, `create`, `update`, `delete`                                                     |
| `kaiten instances`         | `list`, `get`, `create`, `update`, `delete`, `metadata set\|unset`, `audit-trails`, `usage list\|get\|report\|history\|export`, `usage resources list\|delete` |
| `kaiten licenses`          | `list`, `get`, `create`, `update`, `delete`, `entitlements list\|get\|associate\|update\|delete` |
| `kaiten entitlements`      | `list`, `get`, `create`, `update`, `delete`                                                     |
| `kaiten entitlement-groups`| `list`, `get`, `create`, `update`, `delete`, `add-entitlement`, `remove-entitlement`, `usage`   |
| `kaiten feature-flags`     | `list`, `get`, `create`, `update`, `delete`                                                     |
| `kaiten components`        | `list`, `get`, `create`, `update`, `delete`                                                     |
| `kaiten releases`          | `list`, `get`, `create`, `delete`                                                               |
| `kaiten service-accounts`  | `list`, `get`, `create`, `update`, `delete`, `tokens list\|create\|delete`                      |
| `kaiten deployment-zones`  | `list`, `get`, `create`, `update`, `delete`                                                     |
| `kaiten billing`           | `settings`, `capabilities`, `health`, `sync`, `close-periods`, `handoff`, `invoices`, `subscriptions`, `prices`, `addons`, `instance-addons`, `vouchers`, `publishable-keys`, `customer-sessions`, `customers` |
| `kaiten ai`                | `models list\|get\|create\|update\|delete`, `conversion-rules list\|get\|create\|update\|archive`, `report`, `inferences list`, `reservations list` |
| `kaiten config`            | `set`, `unset`, `view`                                                                          |
| `kaiten doctor`            | Validate configuration and API connectivity                                                     |
| `kaiten version`           | Print version, commit and build date                                                            |

`kaiten <command> --help` lists every flag.

## Usage

### Reading

```shell
kaiten customers list
kaiten licenses get team-v1 --output yaml
kaiten licenses entitlements list team-v1
kaiten instances audit-trails acme-production --event-name INSTANCE_UPDATED --after 2026-01-01T00:00:00Z --limit 100
```

`--output` (or `KAITEN_OUTPUT`) selects `table`, `json`, `yaml` or `ndjson` (one compact
JSON document per line: one per row of a list).

Without it, the format follows what the command returns. A list prints a table. A single
resource (`get`, `create`, a usage report, a new token) prints YAML, and so does
`--output table` there, a single resource having no columns. A command the API answers
with no body (`delete`, most `update`s) prints one line, or a document with a `message`
key under `--output json` and `--output yaml`.

JSON and YAML output carry the same document: the API's field names and values, in the
same order.

### Writing

Every `create` and `update` accepts its input three ways. They are mutually exclusive.

```shell
# Inline flags, for the fields a resource has
kaiten customers create --name "Acme Corp" --external-customer-id crm-4711

# A JSON or YAML file; "-" reads stdin
kaiten instances create --file instance.yaml
cat instance.json | kaiten instances update acme-production --file -

# An inline JSON or YAML payload
kaiten components create --payload '{"name": "api", "version": "1.4.0"}'
```

Feature flags carry targeting rules and variants, so `feature-flags create` and
`update` take `--file` or `--payload` only.

A file or a payload uses the API's field names, in JSON or in YAML, and both make the
same request:

```yaml
# customer.yaml
name: Acme Corp
externalCustomerId: crm-4711
```

A YAML document is read as the JSON it stands for. A value written bare for a text field
stays text (`version: 1.0` is the version `1.0`), and a YAML key the request has no field
for is an error that names the key, before anything is sent. JSON skips such a key
instead, so a resource printed with `--output json` can be edited and written back with
the fields only the API sets (`id`, `createdAt`, ...) still in it; printed as YAML, it has
to lose them first.

With inline flags, `instances update` keeps what its optional flags leave out: the
deployment zone, the slug, and the metadata, which the command reads from the instance and
sends back unless `--metadata-json` gives another (`--metadata-json '{}'` clears it).

To change some metadata keys and keep every other one, without sending the instance,
`instances metadata` patches them. `--string KEY=VALUE` sets text and `--json KEY=JSON`
any JSON value (a number, a boolean, a list, an object); both repeat, and one invocation
is one request. A value replaces the stored one whole, lists and objects included.

```shell
kaiten instances metadata set acme-production --string region=eu-west \
  --json seats=40 --json 'tags=["beta","emea"]'
kaiten instances metadata unset acme-production legacy-plan
# Or the keys to merge as JSON or YAML; null removes a key
kaiten instances metadata set acme-production --payload '{"region": "eu-west", "legacy-plan": null}'
```

The merged metadata is validated against the instance metadata fields the organization
declares, and a refusal exits `5` with nothing changed. These commands need a Kaiten
release that accepts `metadata` on `PATCH /instances/{slug}`; an older one refuses the
request, also with `5`.

### Licenses and entitlements

```shell
kaiten licenses entitlements associate team-v1 seats --number 25
kaiten licenses entitlements associate team-v1 sso --boolean=true
kaiten licenses entitlements associate team-v1 limits --object-payload '{"max": 10}'

# A soft limit: 1000 orders a month, refused past 1200
kaiten entitlements create --name "Monthly orders" --slug monthly-orders --type NUMBER \
  --aggregation-method SUM --reset-period MONTH --warning-threshold-percent 80
kaiten licenses entitlements associate team-v1 monthly-orders --number 1000 --overage-percent 20

# Change the value; the grant keeps its 20 % allowance
kaiten licenses entitlements update team-v1 monthly-orders --number 1500
```

The API replaces an entitlement or a grant with what it is sent, resetting what the request
leaves out. So both update commands read the resource first and send back what the
invocation does not change, each in its own way:

- `entitlements update` does it with inline flags: every field the flags do not name is
  sent back as it was read, so a periodic entitlement keeps its window, which the API
  refuses to see dropped. `--file` and `--payload` are sent as written there, and carry
  every field the entitlement keeps.
- `licenses entitlements update` does it whenever `--overage-percent` is absent, whatever
  carries the value: `--number`, `--boolean`, an object, or `--file` and `--payload`, which
  hold the value and nothing else. The grant keeps its allowance when the new value is a
  finite number. `--overage-percent` sets another, and the grant is then not read.

#### Combined entitlements

A combined entitlement's usage is the weighted sum of the usage of other entitlements,
its sources. It is shown, never enforced: each source is still reported, granted and
limited on its own, and the combined entitlement takes no usage report and no License
grant. Give each source with `--source <entitlement-slug>=<weight>`, at least two; the
weight is an exact decimal, and a source written without one weighs 1.

```shell
# Research credits: one scrape is worth 0.4 credit, one crawl a whole one
kaiten entitlements create --name "Research credits" --slug research-credits \
  --type NUMBER --aggregation-method SUM \
  --source scrape-credits=0.4 --source crawl-credits

# Replace the sources and weights as a whole
kaiten entitlements update research-credits --source scrape-credits=0.5 --source crawl-credits
```

The sources are NUMBER entitlements aggregated by `SUM` or `COUNT`, counting per
instance and sharing one reset window, which the combined entitlement takes. Changing
the sources re-values the usage every instance reads, the current window included.
An inline `entitlements update` that names no `--source` sends the sources back as it
read them; `--file` and `--payload` must carry them, as `entitlements get --output json`
prints them. `entitlements list` shows them in its `SOURCES` column, in the form
`--source` takes: `--source scrape-credits=0.4,crawl-credits` is the same as the two flags
above.

#### Entitlements counted per resource

`--limit-scope RESOURCE` makes a NUMBER entitlement keep one counter per resource of an
instance (a project, a site), each measured against the same limit. Whether an
entitlement is combined and its limit scope are set once, at creation.

```shell
kaiten entitlements create --name "Seats per workspace" --slug seats-per-workspace \
  --type NUMBER --aggregation-method SUM --limit-scope RESOURCE
```

Usage metering below shows how to report and read it per resource.

The API numbers the versions of a license itself. `licenses create` has no `--version`,
and on `licenses update` the flag does not set the version: it states the one the license
is expected to have, and the API refuses the update when the license has another.

### Usage metering

```shell
# Report a delta (the default behaviour) or set the absolute value
kaiten instances usage report acme-production api-calls --value 1
kaiten instances usage report acme-production seats --value 18 --behavior set

kaiten instances usage list acme-production
kaiten entitlement-groups usage compute acme-production
```

A report without a key is sent once and never retried: if it fails in flight, it may
or may not have been counted. Give it a `--transaction-id` and Kaiten applies it at
most once per key, so the CLI retries it on network errors and on 500, 502, 503 and
504, and running the same command again is safe. A report the server had already
counted is answered from the first time, with a note on stderr; stdout is unchanged.

```shell
kaiten instances usage report acme-production tokens --value 1200 \
  --transaction-id llm-call:9f2c:tokens
```

A key already used for a different report exits `5`: send a correction as a new
report under a new key.

The usage history lists every accepted report, with the counter before and after it
and the limit it was gated on. The range defaults to the last 30 days.

```shell
kaiten instances usage history acme-production tokens --from 2026-10-01T00:00:00Z

# Stream it as CSV (default) or NDJSON: one pair, up to 366 days per run...
kaiten instances usage export acme-production tokens > tokens.csv
# ...or the whole organization, up to 31 days per run, narrowed if needed
kaiten instances usage export --from 2026-09-01T00:00:00Z --to 2026-10-01T00:00:00Z \
  --format json --output-file usage-september.ndjson
```

`--instance-id` and `--entitlement-id` reach deleted instances and entitlements,
whose reports are kept. A `--from` before the start of the organization's history
exits `5`. Exports are written as they arrive and are not bound by the CLI's request
timeout; `--output-file` only takes its final name once the export is complete.

On an entitlement counted per resource, `--resource-key` names the resource: the
product's own identifier for it, 1 to 128 characters of letters, digits, `.`, `_`, `:`
and `-`. The first accepted report for a resource creates its counter. The entitlement's
own usage is its highest counter, with how many resources hold one and how many are at
the limit.

```shell
kaiten instances usage report acme-production seats-per-workspace --value 1 \
  --resource-key workspace:42
kaiten instances usage get acme-production seats-per-workspace --resource-key workspace:42
kaiten instances usage history acme-production seats-per-workspace --resource-key workspace:42
kaiten instances usage export acme-production seats-per-workspace --resource-key workspace:42

# Every resource with its counter, and forgetting one once it is gone from the product
kaiten instances usage resources list acme-production seats-per-workspace
kaiten instances usage resources delete acme-production seats-per-workspace workspace:42
```

The usage of a combined entitlement lists its sources, each with its own usage and limit
before its weight. `usage list` sums both kinds up in its `DETAIL` column:

```text
ENTITLEMENT          LICENSE  VALUE                                          DETAIL
research-credits     team-v1  {"type":"number","value":240,"event_count":9}  sources: scrape-credits 300 x 0.4, crawl-credits 120 x 1
seats-per-workspace  team-v1  {"type":"number","value":5,"event_count":5}    resources: 6, 2 at limit
```

A refusal that comes from the kind of entitlement (a report on a combined one, a report
without `--resource-key` on one counted per resource, too many resources on an
instance) exits `5` with a line that says what to do, followed by the API's own
message.

### Billing

```shell
# Invoices: filter, export, settle
kaiten billing invoices list --overdue --customer acme
kaiten billing invoices list --updated-since 2027-01-01T00:00:00Z --output json
kaiten billing invoices export --from 2027-01-01T00:00:00Z --to 2027-02-01T00:00:00Z \
  --granularity invoice --output-file january.csv
kaiten billing invoices mark-paid inv_123 --external-reference WIRE-9
kaiten billing invoices void inv_123 --reason "duplicate" --yes

# The accounting handoff: lease a batch, book it, acknowledge each invoice
kaiten billing handoff claim --limit 50 --lease 30m --output ndjson > batch.ndjson
kaiten billing handoff ack inv_123 --lease-id lease_456 --external-reference ACC-2027-0001

# Subscriptions, prices, add-ons and vouchers take their body from --file or --payload
kaiten billing subscriptions subscribe acme-prod --payload '{"basePriceId":"price_1"}'
kaiten billing prices preview team-v1 --file scenario.yaml
kaiten billing instance-addons set-quantity acme-prod extra-seats --quantity 5
```

Amounts are printed in the currency's minor units, as the API carries them. An
acknowledgement with `--lease-id` for an invoice another claim took since exits `5`.

### AI credit control plane and accounting

The AI commands manage the model catalogue and credit conversion rules, and
record or inspect usage accounting. They do not configure provider credentials or
execute inference. Conversion rules belong to a **specific license version slug**
(for example `team-v2`), not its license family.

```shell
kaiten ai models list --vendor acme --modality TEXT --output json
kaiten ai models get assistant-v1
kaiten ai models create --payload \
  '{"slug":"assistant-v1","name":"Assistant","vendor":"acme","modality":"TEXT","status":"ACTIVE","vendorCosts":{"currency":"USD","perInputToken":"0.000000000001"}}'
kaiten ai models update assistant-v1 --payload '{"status":"DEPRECATED"}'
kaiten ai models delete assistant-v1 --yes
kaiten ai conversion-rules list team-v2 --entitlement ai-credits
kaiten ai conversion-rules create team-v2 --payload \
  '{"entitlementSlug":"ai-credits","modelSlug":"assistant-v1","rates":{"perInputToken":"0.000001","perOutputToken":"0.000002"}}'
kaiten ai conversion-rules update team-v2 rule-123 --file rule.yaml
kaiten ai conversion-rules archive team-v2 rule-123 --yes

# Reserve estimated quantities, then commit actual quantities under the SAME identity.
# These only record accounting; invoke your provider separately.
kaiten ai report acme-prod ai-credits --payload \
  '{"value":{"type":"ai_usage","phase":"reserve","transactionId":"call-123","model":"assistant-v1","requestType":"COMPLETION","usage":{"inputTokens":100,"outputTokens":50}}}'
kaiten ai report acme-prod ai-credits --payload \
  '{"value":{"type":"ai_usage","phase":"commit","transactionId":"call-123","model":"assistant-v1","requestType":"COMPLETION","requestStatus":"SUCCESS","usage":{"inputTokens":120,"outputTokens":60}}}'
kaiten ai inferences list acme-prod ai-credits --transaction-id call-123 --output json
kaiten ai reservations list acme-prod ai-credits

# Preview: the commands below require a Kaiten release that serves them (to be set),
# where AI usage is behind a platform flag that is off by default.
# What the provider charged, as evidence beside the catalogue's cost (commit only).
kaiten ai report acme-prod ai-credits --file commit.json --vendor-cost 0.0123
# Why it was charged: rule snapshot, licence, warnings, vendor cost, refunds.
kaiten ai inferences list acme-prod ai-credits --authorized false --model-slug assistant-v1
# Every instance and pool of the organization.
kaiten ai inferences list --instance acme-prod --status RELEASED --output ndjson
# Give credits back; asks for confirmation unless --yes.
kaiten ai inferences refund acme-prod ai-credits call-123 --credits 3.5 --reason "duplicate call"
```

Writes take exactly one `--file` (JSON/YAML, `-` for stdin) or `--payload`.
Model slugs are immutable; an update may omit `slug` or repeat the targeted slug.
Vendor costs, conversion rates, credit bounds and fractional `usage.units` must be
**quoted decimal strings**, including in YAML; they are never converted to
floating-point numbers.

Update commands first GET the current resource, then merge the authored patch
into a writable-field-only PUT. Model updates preserve omitted fields and merge
individual `vendorCosts` dimensions and metadata keys. Slug and modality are
immutable. Rule updates preserve omitted selectors, credit caps and error policy;
`rates` is required and replaces the entire rates map. Entitlement, model and
request-type selectors are immutable: omit them or echo their current values.
An explicit `maximumCreditsPerRequest: null` clears the maximum cap; it does not
permit clearing selectors.

The API has no compare-and-swap/conditional update contract. Another writer
between the GET and PUT can be overwritten; coordinate concurrent changes to the
same model or conversion rule.

AI usage read values remain numeric credit counters, with an optional `ai` outcome
on report responses; `ai_usage` is calculation input, not a read-value type.

AI reports require `value.transactionId` and `phase` (`reserve` or `commit`), with
`behavior` omitted or `append`. No `Idempotency-Key` header is sent. Each command
sends once: after an uncertain failure, rerun the **identical phase and body** with
the same transaction identity. Do not start the provider call after a refused or
uncertain reserve. Numeric adjustments use `instances usage report` with
`--behavior append`, not `ai report`; refund an AI inference's charge with
`ai inferences refund`, which links the refund to the inference.

`--vendor-cost` sets `value.vendorCost`, what the provider charged in USD, on a
commit only (never on a reserve or a `NOT_SENT` commit). It never changes the
credits charged, and it is part of the commit's identity: a rerun must pass the
byte-identical string (`0.01` is not `0.010`), or the API answers 409.

`ai inferences refund` sends an `Idempotency-Key`: `--idempotency-key`, or a
generated one printed on stderr. After an uncertain failure, rerun with that key
and the same `--credits` and `--reason`: the API applies the refund once and the
CLI notes a replay. Without `--credits` it refunds everything left. Refusals say
why (not committed, nothing left, more than is left with the amount that is,
key reused, pool no longer granted).

Model and inference lists return **one page**. JSON/YAML (also the default/table
fallback) preserve the page envelope and cursor; use `--cursor` and `--limit` to
continue. NDJSON emits one record per item, without the page envelope. Inference
lists accept `--from`, `--to`, `--status`, `--transaction-id`, `--authorized`,
`--model-slug`, `--model` (as sent, exact) and `--request-type`; without an
instance and pool they list the organization's records, which `--instance` and
`--entitlement` narrow. In table output, inference lists show the rule that priced
each record and how it matched, its licence, vendor cost (reported / computed),
warnings and refunded credits, and conversion-rule lists show who created and last
updated each rule and whether a licence or an add-on grants its pool; JSON and YAML
carry every member. Reservations show open holds only.

### Service accounts and tokens

```shell
kaiten service-accounts tokens create deploy-bot --name "zone-eu-west-1" \
  --scope write:instances --scope read:feature_flags \
  --expires-at 2026-12-31T00:00:00Z
```

The plaintext token is printed once; the API stores a hash.

```shell
kaiten service-accounts delete deploy-bot
```

Deleting a service account revokes every token it still holds, in the same operation:
they stop authenticating at once. The rows the account wrote keep it as their author,
and its slug can be given to a new account. An account the organization does not hold
exits `4` with `ServiceAccount.NotFound`. The command needs a Kaiten release that serves
`DELETE /service-accounts/{slug}`.

On Kaiten Cloud, an organization holds as many service accounts as its license allows:
a `create` past that number exits `5` with `CreateServiceAccount.EntitlementLimitReached`,
and a deleted account no longer counts.

### Destructive commands

`delete`, `remove-entitlement`, `config unset` and the billing commands that
cannot be undone (`invoices void`, `invoices write-off`, `subscriptions cancel`,
`instance-addons detach`, the `revoke`s, ...) echo their target and ask for
confirmation. When stdin is not an interactive terminal they refuse to run instead of
prompting, so scripts and CI pipelines pass `--yes`:

```shell
kaiten customers delete acme --yes
```

Without `--yes` (`-y`), a run that cannot prompt changes nothing and exits with code `2`.
At the prompt, any answer but `y` or `yes` cancels the command, which exits with code `1`.

## Exit codes

Every command reports the kind of failure through its exit code, so a script can
branch on it without parsing the error text.

| Code  | Meaning                                                                                                                                              |
| ----- | ---------------------------------------------------------------------------------------------------------------------------------------------------- |
| `0`   | The command succeeded.                                                                                                                               |
| `1`   | The command failed for a reason the CLI could not classify.                                                                                          |
| `2`   | Wrong invocation: an unknown command or flag, the wrong number of arguments, a nonsensical flag combination, or a configuration the CLI cannot use. |
| `3`   | The API refused the credentials or the operation (HTTP 401, 403).                                                                                    |
| `4`   | The addressed resource does not exist (HTTP 404).                                                                                                    |
| `5`   | The API understood the request and refused it: a validation failure, a conflict, a rate limit (any other HTTP 4xx). Retrying unchanged will not help. |
| `6`   | The operation did not happen for reasons outside your control: the API could not be reached, timed out, or answered HTTP 5xx. Retrying may help.     |
| `130` | The run was cancelled by `SIGINT` or `SIGTERM`.                                                                                                      |

```shell
kaiten customers get acme || case $? in
  4) echo "no such customer" ;;
  6) echo "kaiten is unreachable, retrying later" ;;
esac
```

## Development

Install [Task](https://taskfile.dev) and Go 1.25+. Tools run through
`go run <tool>@<version>` against the versions pinned in `Taskfile.yml`, so local runs
match CI.

```shell
task build          # bin/kaiten
task test           # go test -race -shuffle=on -cover ./...
task lint           # golangci-lint, the version CI runs
task fmt            # gofumpt + gci
task vuln              # govulncheck over reachable code
task release:check     # validate .goreleaser.yaml and the install scripts
task release:snapshot  # build every release artifact into dist/, publish nothing
```

The API client is [`github.com/kaitencloud/sdk-go`](https://github.com/kaitencloud/sdk-go);
a change to a request or response shape belongs there. This repository holds the
command surface: flags, input sources, output formatting, confirmation prompts and
exit codes.

### Releasing

Releases are automatic. Nobody pushes a tag.

1. Every merge to `main` runs `.github/workflows/release.yml`.
   [release-please](https://github.com/googleapis/release-please) reads the
   [Conventional Commit](https://www.conventionalcommits.org/) messages since the last
   release and opens, or updates, one pull request titled `chore: release X.Y.Z`. It
   bumps the version in `.release-please-manifest.json` and adds the entry to
   `CHANGELOG.md`.
2. Merging that pull request is the release. release-please tags `vX.Y.Z` and creates
   the GitHub release with the changelog entry. GoReleaser (`.goreleaser.yaml`) then
   builds and attaches everything the Installation section points at: the six binaries
   and their archives with completions, `checksums.txt`, the `.deb`/`.rpm`/`.apk`
   packages and the `ghcr.io/kaitencloud/cli` image, each with a build-provenance
   attestation (`gh attestation verify <file> --repo kaitencloud/cli`).

The commit types decide the version. Before 1.0.0, `fix:` bumps the patch, and `feat:`
and breaking changes (`feat!:`, or a `BREAKING CHANGE:` footer) bump the minor. From
1.0.0, `feat:` bumps the minor and breaking changes the major. `perf:`, `revert:` and
`build:` (dependency bumps included) cut a patch too; `docs:`, `chore:`, `ci:`, `test:`,
`refactor:` and `style:` get no changelog entry and cut no release on their own. To force a version, pre-releases included, add a
`Release-As: 1.2.0-rc.1` footer to a commit. A pre-release is published as a GitHub
pre-release: the install scripts' "latest" and the `latest` image tag keep pointing at
the last stable version.

If the GoReleaser job fails after the tag exists, fix the cause and run the Release
workflow by hand (**Actions → Release → Run workflow**) with that tag.

`task release:snapshot` builds every artifact locally into `dist/` without a tag, and
`task release:check` validates the configuration and the install scripts; CI runs the
latter on every pull request.

One-time setup, for maintainers:

- A GitHub App installed on this repository with **Contents**, **Pull requests** and
  **Issues** set to read and write. Its ID goes in the `RELEASE_APP_ID` Actions
  variable and its private key in the `RELEASE_APP_PRIVATE_KEY` Actions secret.
  release-please needs it because the release pull request has to run the required
  checks, and GitHub starts no workflow for a pull request opened with `GITHUB_TOKEN`.
- After the first release, make the `cli` package public in the organization's
  package settings; new GHCR packages start private.
- Leave immutable releases off: GoReleaser attaches the artifacts to the release
  release-please has already published.

## Contributing

Issues and pull requests are welcome. Before opening one, run `task fmt`, `task lint`
and `task test`. A new command or flag should come with a test in `internal/cmd`, and
a change to what a command prints should keep `--output json` and `--output yaml`
stable, since scripts depend on them.

## License

The Kaiten CLI is open source and licensed under the
[Apache License, Version 2.0](./LICENSE).

By contributing, you agree to certify your contribution under the
[Developer Certificate of Origin 1.1](./DCO.md).

The Kaiten name and logos are not licensed under Apache-2.0. See the
[Kaiten trademark policy](https://github.com/kaitencloud/kaiten/blob/main/TRADEMARKS.md).
