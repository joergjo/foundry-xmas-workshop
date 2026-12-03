# Santa Delivery Operations MCP Server

A read-only [MCP](https://modelcontextprotocol.io/) server built with the
[official Go SDK](https://github.com/modelcontextprotocol/go-sdk). It exposes
fictional Santa delivery data and aggregate transport capacity over Streamable
HTTP. All operational JSON is embedded in the binary; no runtime data files,
database, or external services are needed.

## Run locally

Use Go **1.27.4** or later. Run the following commands from this `mcp` directory.
For a loopback-only workshop without authentication:

```sh
go run . -addr=127.0.0.1:8080 -insecure
```

Insecure mode logs a warning. Without `-insecure`, or with `-insecure=false`,
startup fails unless **both** `SANTA_API_KEY_1` and `SANTA_API_KEY_2` are nonblank.
Set these variables to independently generated random secrets in your shell
before starting secure mode:

```sh
go run . -addr=127.0.0.1:8080
```

| Setting | Default / behavior |
| --- | --- |
| `-addr` | `:8080` (all interfaces); use `127.0.0.1:8080` for local Go runs |
| `-insecure`, `-insecure=true` | Disable authentication and log a warning |
| `-insecure=false` | Require both key environment variables; this is the default |
| `SANTA_API_KEY_1`, `SANTA_API_KEY_2` | Either key is accepted via the `santa-api-key` request header |
| `/mcp` | Stateless Streamable HTTP; authentication covers initialization, discovery, and calls |
| `GET /healthz` | Public `{"status":"ok"}` health response; no keys or dataset details |

Duplicate key headers are rejected. Keys are read only at startup; rotate one
key, restart the server, update clients to that key, then rotate the other key
and restart again. Keep both variables populated throughout.

> [!WARNING]
> API keys do not encrypt HTTP traffic. Keep local ports on loopback and put a
> remotely accessible server behind an externally managed HTTPS endpoint. Remote
> MCP clients must support the custom `santa-api-key` header; this is not an OAuth
> server. Never use `-insecure` on a publicly reachable endpoint.

## Tools

All tools return structured JSON plus matching JSON text content. The seven
dataset tools omit internal `metadata` and `snapshot_id` fields while preserving
operational fields such as `observed_at_utc`, `planning_assumptions`, nulls, and
arrays.

| Tool | Optional exact-ID arguments |
| --- | --- |
| `get_delivery_policies` | `policy_id`, `region_id` |
| `get_delivery_requests` | `delivery_request_id` |
| `get_gift_types` | `gift_type_id` |
| `get_regions` | `region_id` |
| `get_reindeer_availability` | `reindeer_id` |
| `get_reindeer` | `reindeer_id` |
| `get_weather_conditions` | `region_id` |

Omitting a filter returns the full collection. IDs are case-sensitive; unknown
or empty IDs produce tool errors rather than an unfiltered result. A match
remains a one-element array. Policy filters narrow `policies` and
`regional_rules`, respectively; both can be supplied, and shared
`planning_assumptions` are preserved. Other arrays remain unfiltered.
Wrong filter types and unexpected arguments produce `INVALID_ARGUMENTS`.
Unknown IDs produce `UNKNOWN_POLICY`, `UNKNOWN_REGION`,
`UNKNOWN_DELIVERY_REQUEST`, `UNKNOWN_GIFT_TYPE`, or `UNKNOWN_REINDEER`.

### Aggregate capacity

`get_delivery_capacity` requires `region_id`, `gift_type_id`, and `gift_count`.
It implements the [capacity contract](data/operations/capacity-tool-contract.json):

```text
required_capacity_gu  = gift_count * gift_units_per_item
available_capacity_gu = sum(remaining_capacity_gu for available reindeer)
capacity_sufficient   = required_capacity_gu <= available_capacity_gu
```

The embedded baseline has **1040 gift units** available. Counts and products
must fit a nonnegative signed 64-bit integer. Only JSON integer notation such
as `100` is accepted; decimals (`100.0`), exponent notation (`1e2`), and numeric
strings are rejected.

Validation order is region, gift type, count. Errors are `UNKNOWN_REGION`,
`UNKNOWN_GIFT_TYPE`, and `INVALID_GIFT_COUNT`, including missing/invalid counts
and arithmetic overflow. Tool failures use MCP `isError: true` with a JSON
`{"error":{"code":"...","message":"..."}}` text payload (omitting
`structuredContent`); authentication failures use HTTP 401.

> [!IMPORTANT]
> Capacity is **not feasibility**: region is validated but does not affect the
> sum. Range, handling suitability, regional rules, weather, and assignment
> conflicts are excluded. Calls never reserve or reduce capacity. Dataset
> timestamps describe a fictional workshop snapshot, not current conditions.

## Connect and call tools

Point your MCP client's Streamable HTTP connection to
`http://127.0.0.1:8080/mcp`, with the header `santa-api-key` set to either active
key. There is no stdio or legacy SSE endpoint.

For a secure server and exported `SANTA_API_KEY_1`, this shell helper sends
JSON-RPC requests:

```sh
mcp_call() {
  curl --fail-with-body --silent --show-error \
    http://127.0.0.1:8080/mcp \
    --header "santa-api-key: $SANTA_API_KEY_1" \
    --header 'Content-Type: application/json' \
    --header 'Accept: application/json, text/event-stream' \
    --header 'MCP-Protocol-Version: 2025-11-25' \
    --data "$1"
  printf '\n'
}

mcp_call '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"curl","version":"1"}}}'
mcp_call '{"jsonrpc":"2.0","method":"notifications/initialized"}'
mcp_call '{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}'
mcp_call '{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"get_reindeer_availability","arguments":{"reindeer_id":"R01"}}}'
mcp_call '{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"get_weather_conditions","arguments":{"region_id":"REG-IS"}}}'
mcp_call '{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"get_delivery_capacity","arguments":{"region_id":"REG-DE","gift_type_id":"GIFT-STD","gift_count":100}}}'
```

For insecure mode, omit the key header. The capacity example's structured result
is:

```json
{
  "region_id": "REG-DE",
  "gift_type_id": "GIFT-STD",
  "gift_count": 100,
  "gift_units_per_item": 1,
  "required_capacity_gu": 100,
  "available_capacity_gu": 1040,
  "capacity_sufficient": true
}
```

## Docker and Compose

Use this directory as the build context. The image is a multi-stage build with
a static executable running as non-root in a minimal, read-only-compatible
runtime. It contains no shell or HTTP utilities and needs no data mounts.

```sh
cp .env.example .env
# Replace both placeholders in .env with random secrets before starting.
docker compose up --build -d
curl --fail http://127.0.0.1:8080/healthz
docker compose logs santa-mcp
docker compose down
```

Compose requires both variables, keeps authentication enabled, and publishes
the port on loopback only. Real `.env` files are ignored by Git and excluded
from the build context. Do not commit keys or pass them as build arguments.
Compose reads `.env` automatically; it does not export its values to your shell
for the curl examples above.

To run the image directly, pass both exported keys at runtime:

```sh
docker build -t santa-mcp .
docker run --rm -p 127.0.0.1:8080:8080 \
  -e SANTA_API_KEY_1 -e SANTA_API_KEY_2 santa-mcp
```

An explicitly unauthenticated, loopback-only container needs no keys:

```sh
docker run --rm -p 127.0.0.1:8080:8080 santa-mcp -insecure
```

The default image entrypoint also accepts `-insecure=false`. Stop containers
normally for graceful shutdown.

## Deploy to Azure Container Apps Express

[`deploy.sh`](deploy.sh) creates a resource group, an Express environment, and
an app with HTTPS ingress forwarding to port 8080. It keeps API-key authentication
enabled, stores both keys as Container Apps secrets, and scales from zero to one
replica. Running the script creates billable Azure resources.

Install Azure CLI and the `containerapp` extension (version **1.3.0b4** or later),
then sign in with `az login`. Use a region that
[supports Express](https://learn.microsoft.com/azure/container-apps/express-overview#region-availability).
The script uses the currently selected Azure CLI subscription. Select it with
`az account set --subscription "<subscription-id>"` before running the script.

From this directory, publish the `linux/amd64` image and deploy:

```sh
make release
az account set --subscription "<subscription-id>"
export RESOURCE_GROUP="santa-mcp-rg"
export LOCATION="swedencentral"
# Export SANTA_API_KEY_1 and SANTA_API_KEY_2 securely before running.
bash deploy.sh
```

`IMAGE_NAME` defaults to `joergjo/santa-mcp`; `IMAGE_TAG` defaults to the short
HEAD commit SHA, matching `make release`. Export either variable to override it
for both commands. The image must already be published and anonymously pullable.
`APP_NAME` and `ENVIRONMENT_NAME` default to `santa-mcp` and `santa-mcp-env`.
Secrets must be exported in the shell; the script does not read `.env`.

The script prints the HTTPS `/mcp` and `/healthz` URLs. Configure clients with
the MCP URL and a `santa-api-key` header containing either key.

## Develop

The canonical operational files are in [`data/operations`](data/operations),
moved here from the repository-level `data/operations` to support `go:embed`
without copies or additional Go packages. Policy knowledge documents remain in
[`../data/documents`](../data/documents). Edit the JSON and rebuild to change
the snapshot; startup validates IDs, references, and capacity arithmetic.

All Go source stays in package `main`. Logging uses structured JSON on stderr
with UTC timestamps. The server handles interrupt/termination signals and
drains requests on shutdown.

```sh
go fmt ./...
go vet ./...
go test ./...
go test -race ./...
go build .
```
