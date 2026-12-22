# Metrics ledger tool

`tools/oe-metrics METRICS.json` decodes a `run --metrics` document into the
per-day ledger the M1e probes hand-jq'd (PLAN tool item, 2026-12-22).

- **verified** (our build, `cmd/openemergence/metrics.go`): the metrics doc is
  `{terrain, days:[{day, population, food, actions, buildings, births,
  stock:{food,wood,stone,fish}, deaths:[{name,cause}], jobs}], sources, classes,
  asks}` — the tool prints per day pop, stock food/wood/stone/fish, births,
  deaths with causes, the jobs map (keys_unsorted = JobNames order) and house
  count, then run totals, then supply-vs-demand.
- **verified** (our build): supply-vs-demand at hunger +1/tick, EatRelief 30,
  DayTicks 144: demand = ceil(pop*144/30); supply = stock.food delta + eat
  actions (day 0 baseline = its own stock, so supply = eat). Seed-1 1440 ticks:
  totals supply 837 vs demand 938 (deficit -101), births 0, deaths 2
  (Tomas/Rosa:starved) — a measurement of this build, not a target fact.
- Exit codes: missing/malformed file rc 1, usage rc 2 (pinned by
  `TestOeMetricsTool`, `cmd/openemergence/oe_metrics_tool_test.go`).
- jq 1.7 quirk found: `a, b as $x | c` binds only `b`, and a def after `.days as
  $d |` sees `$d` — the tool builds one object then commas it out.

Related: [[Serve probe]], [[Checks yardstick]].