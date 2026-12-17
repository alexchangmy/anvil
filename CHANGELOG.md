# Changelog

## v0.3.0 — 2026-12-17

Compatible additions; no migration, and the deploy tools bundle is unchanged from v0.1.4. Pin, regenerate and
rebuild the client as for any release.

- Datatable: `datatable.FilterRefused(message, args)` is the answer of a request filter that the client must
  narrow, for example one that would judge too many rows. The response is a 422 with the translated message
  and the path of that filter (`/body/filters/0` for a query, `/query/request/filters/0` for an export's
  download). Before, every resolver error was a 500. See [request
  filters](docs/guides/datatable.md#recipe-request-filter).
- Database: `database.ClockOf(executor)` returns the application clock behind an executor, so a request filter
  can judge time like the rest of the application.
- Generated client: `TableMetadata.filters` describes the filters a table declares beside its columns (name,
  label, kind, operators, enum cases), so a table UI can render them. It is optional and absent on a table
  without such filters.
- Plain WebSocket: `plain.Limits.Backpressure` stops reading instead of closing when a connection is over its
  message rate, input queue or byte budget, for a trusted peer that streams in bulk; it needs `MaxQueuedBytes`
  of at least `InboundQueue` + 2 messages. `MessagesPerSecond` accepts up to 10,000 (was 256). The default
  behavior is unchanged. See [limits](docs/guides/websocket-plain.md).
- Database: `database.AllowRepeatedStatements(ctx, limit)` allows a known, bounded repeat for one request or
  one loop and counts it apart from the rest of the request, so a test does not have to raise the detector's
  threshold for the whole application. See [the
  recipe](docs/guides/database-runtime.md#recipe-fail-on-repeated-statements).
- Repeated-statement reports: the framework's own transaction settings are no longer counted or reported as
  "untrusted statement", and statements of exports, after-commit callbacks and other framework-run work name
  the application's call site instead of "unavailable".
- Attachments: deleting an owner, clearing a collection or replacing files records the cleanup with one
  update, and one insert per 1000 files, instead of two statements per file. Removing the stored files after
  the commit still settles each file on its own.
- Jobs: `jobs.EnqueueMany` writes captured jobs to the transactional outbox with one insert per 1000 jobs, all
  or none.
- ORM: a relation load over its budget names the limit to change (`RelationLimits.MaxRows` and
  `orm.WithRelationLimits`).

## v0.2.0 — 2026-12-17

Compatible additions; no migration, and the deploy tools bundle is unchanged from v0.1.4. Pin, regenerate and
rebuild the client as for any release.

- ORM: `HasMany.Limit(n)` loads at most n related rows per parent in the relation's order, for example the
  newest 50 installs of each phone on a page:
  `PhoneLinks.Installs.OrderBy(orm.Desc(Installs.CreatedAt)).Limit(50)` inside `With`. One statement per key
  batch; with an index on the foreign key and the order it reads only n rows per parent. Direct, polymorphic
  and has-many-through relations support it. See [newest N per
  parent](docs/guides/model-relations.md#recipe-newest-per-parent).
- Datatable: `Spec.RequestFilters` with `datatable.DefineRequestFilter` declares a filter whose condition a Go
  rule builds for each request, with the request context, the read transaction, the trusted authority and the
  parsed values. Use it when SQL cannot express the rule. See [request
  filters](docs/guides/datatable.md#recipe-request-filter).
- Test kit: `dbassert.RepeatedStatements` fails an HTTP test when one request repeats a database statement
  past the detector's threshold, so a query in a loop is found by the test. See [the
  recipe](docs/guides/database-runtime.md#recipe-fail-on-repeated-statements).
- Test kit: removing a test's schema no longer blocks other tests. The wait for its turn held a transaction
  open, which stopped every `CREATE INDEX CONCURRENTLY` in the same database, and the dependency check read
  the whole catalog. One application's suite of 177 tests went from 111 to 78 seconds, and its longest wait
  for a migration from 44 to 4 seconds.
- Test kit: the message of a skipped PostgreSQL or Redis test names the variable to set and the one that turns
  the skip into a failure.
- Guides: [query recipes](docs/guides/query-recipes.md) for common query shapes, and what a join to a
  soft-deleted row drops.

## v0.1.4 — 2026-12-12

- Deploy tools: in a single-role restart on a feature instance, a role that the restarted role depends on, and
  that is not itself restarted, is no longer always watched for a fresh 5 seconds after the stop. When its
  first check passes and systemd reports one consistent start time and invocation for its process, its
  stability is counted from the start of that process; otherwise it is watched as before. Every other
  readiness check is unchanged, and the checks after the start still watch every running role. This usually
  shortens the service gap of such a restart by about 5 seconds. The tools bundle changes; a server gets it
  with a tools upgrade.

## v0.1.3 — 2026-12-12

- Deploy tools: a prepare review printed each operator-side warning (`listener_unencrypted`,
  `cloudflare_ranges_stale`) twice, once from the operator-side check and once from the server plan. It prints
  each once. The tools bundle is unchanged.
- Guides: the server preparation block waits for first-boot initialization and for the apt lock; steps to
  mount a reused upload volume; the rebuilt-server procedure says where the `backup_repository_not_empty`
  refusal comes and that a rerun continues.

## v0.1.2 — 2026-12-11

- Security: the framework toolchain is Go 1.27.5 for GO-2026-7037, GO-2026-7038, GO-2026-7039, GO-2026-7049,
  GO-2026-7051 and GO-2026-7052 (`net/http`, `mime/multipart`, `encoding/json`; denial of service by crafted
  input), and deploy builds gain a reviewed `golang:1.27.5` image pin. Applications set `go 1.27.5` in `go.mod`
  so production builds use it; the deploy builder selects its Go image from that line. `golang.org/x/net` is
  v0.64.0 (and `golang.org/x/crypto` v0.60.0, which it requires).
- No framework source changes. The deploy tools bundle is unchanged from v0.1.1.

## v0.1.1 — 2026-12-11

Deploy tools, from the first bootstrap of a consumer on a rebuilt server. The tools bundle changes; an
existing host takes it with `tools-plan` and `tools-apply`. No host migration step.

- **Closed HTTPS port is reported.** When UFW is active and drops inbound TCP 443 on both IPv4 and IPv6,
  `ACTION=prepare` shows the warning `firewall_https_closed` at review and the host report lists the problem
  of the same name for deployed instances. Deploys and status probes run on loopback and cannot see this.
  The report gains the root-only field `host.network.http_ports`. Nothing is refused: a tunnel-only or
  not yet cut over server is a valid state. TCP 80 is optional (certificates use DNS validation).
- **Used backup bucket is refused early.** A first backup configuration lists the repository path and
  refuses with `backup_repository_not_empty` before it saves a passphrase or creates the stanza. A
  destination changed before first use is listed the same way. Leftover candidate configurations from an
  interrupted run are removed.
- **`package_plan_refused` names the remedy** when installed packages would change: update the server's
  packages, including phased updates.
- **Guides.** "Prepare a new server" in the deployment guide owns the exact package and firewall commands
  (`firewall_inactive` points to it). "Fresh bootstrap on a rebuilt empty server" lists the steps proven
  necessary for an existing profile. The uploads guide states the rule for a reused volume, and the
  maintenance section states what `down`, `up` and `restart` stop and start.
- Dependencies: `github.com/coder/websocket` v1.8.16, `golang.org/x/image` v0.48.0,
  `github.com/nyaruka/phonenumbers/v2` v2.1.0.

## v0.1.0 — 2026-12-10

- Initial release of Anvil: a strongly typed Go backend framework with a Laravel-inspired developer
  experience (application lifecycle, typed ORM and migrations, HTTP and validation, authentication, jobs,
  scheduling, WebSockets, storage, notifications, generated TypeScript contracts, deploy tools).
