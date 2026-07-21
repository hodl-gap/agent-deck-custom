# Investment Dashboard Contract

The web **Dashboard** is a deliberately plain, read-only projection of
`~/.local/share/agent-deck/investment-dashboard/current.json`. It does not
generate theses, infer instruments, or fetch market prices.

## Schema

The file is strict JSON with `schema_version: 1` and an `investments` array.
Every record requires a stable id, investment label, instrument, thesis,
ingestion timestamp, positive ingestion price and currency, and a typed source
reference. A current quote is optional; when present it requires a positive
price, currency, provider, and `as_of` timestamp.

```json
{
  "schema_version": 1,
  "investments": [{
    "id": "stable-id",
    "investment": "Example thesis",
    "instrument": "NASDAQ:EXAMPLE",
    "thesis": "The source-authored investment thesis.",
    "ingested_at": "2026-07-21T06:00:00Z",
    "ingestion_price": {"amount": 100.0, "currency": "USD"},
    "current_quote": {
      "amount": 104.5,
      "currency": "USD",
      "as_of": "2026-07-21T07:00:00Z",
      "provider": "provider-name"
    },
    "source": {"kind": "agent_deck_session", "ref": "session-id"}
  }]
}
```

Unknown fields, duplicate ids, missing required fields, malformed timestamps,
and invalid prices hard-fail the endpoint and surface an error in the UI.

## Quote update boundary

The ingestion price is immutable evidence. Current quotes are separately
timestamped observations. Automatic refresh is intentionally disabled until a
provider adapter, instrument mapping rules, market-calendar behavior, refresh
schedule, rate-limit policy, and failure ownership are chosen. A future updater
should write through a validated command/API and never fetch quotes during a
page request.
