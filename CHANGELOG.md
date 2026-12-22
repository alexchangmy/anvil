# Changelog

## v0.4.0 — 2026-12-22

Compatible additions from a review of the framework against the code four applications wrote by hand; no migration, and the deploy tools bundle is unchanged from v0.1.4. Pin, regenerate and rebuild the client as for any release.

- HTTP: `http.TranslateErrors(http.AnswerWith(http.NotFound, database.NotFound), http.AnswerWith(SlugTaken, database.UniqueViolation))` answers domain causes returned by a handler or preparation callback, and publishes the declared errors with the endpoint. Before, `database.NotFound` from a handler was a 500 unless each feature mapped it. Validation, authentication, authorization and declared HTTP errors are never replaced, and an error whose write committed or may have committed stays a 500. See [translate domain causes](docs/guides/http-application-errors.md#recipe-translate-errors).
- ORM: `orm.SetNullable(column, value)` and `orm.SetNullableIfPresent` write a `value.Nullable` without a branch into `Set` or `SetNull`. `orm.FindMany(ctx, db, table, keys)` returns the visible models of many keys as a map, in batches. `orm.AllWithin(ctx, db, query, max)` returns every row or `orm.ErrRowLimit`, never a truncated list. See [loading by key](docs/guides/model-retrieval.md#loading-by-key-and-bounded-reads).
- ORM: a refused mutation names the case and the `table.column`: undeclared, assigned more than once, or invalid. Before, one message covered all of them.
- Test kit: `dbassert.SchemaMatches(t, ctx, db, tables...)` compares declared models with the migrated PostgreSQL schema and reports missing tables and columns, required columns no model declares, and nullability, key and type differences together. See [the recipe](docs/guides/migrations-and-seeding.md#recipe-schema-check).
- Test kit: `httptest.Call(t, client, endpoint, input)` sends typed input through the endpoint's own route, query, headers and body and returns the typed response; `httptest.CallError` does the same for an expected error. `appstest.RunHTTPS` runs an application behind a test TLS server, so credential routes and `Secure` cookies work. `factory.Override(assignments...)` replaces columns a factory already sets. See [typed calls](docs/guides/developer-tooling-and-testing.md#recipe-typed-endpoint-calls).
- Test kit: a failing `AssertStatus` prints the public error envelope, and `testkit.LogHandler(t)` writes the application's log to the test output.
- Diagnostics: `http.failure_text.enabled` adds bounded error text to the server failure record of the request log. It is off by default and refused outside the `development` and `testing` environments; responses, telemetry and error reports never carry it. See [see why a request failed](docs/guides/isolated-http-tests.md#recipe-failure-cause).
- Performance: typed JSON requests and responses are checked in place. A request with a 100-item response makes 108 allocations instead of 3,800 and takes about half the time. Wire bytes, refusals, issue paths and limits are unchanged. Allocation ceilings now also guard a guarded request, a cache hit, a job execution and a WebSocket publication, and compile-footprint ceilings guard datatable, job and channel declarations.
- Application: a feature declaration refused because its feature is disabled names the declaration kind and the settings key, and a duplicate catalogue message names the locale and key. A process whose settings enable a worker logs a warning for each job of its connection whose policy queue it does not consume; routing is unchanged.
- Console: the `console` package is the application console that projects copied: serve, queue and schedule processes, migrations, seeding, maintenance, contracts, setup, development, scaffolding and typed application commands. `console.Main(application, commands...)` is the whole of `cmd/artisan`; command names, flags, output and exit codes match the copied one. See [the application console](docs/guides/application-console.md).
- Authentication: `ormauth.Provider(name, db, table, eligible)` and `ormauth.PasswordModel(db, table, login, hash)` build a model-backed provider and the lookup, lock, hash and rehash callbacks from a generated table. They read the primary pool. The application still states its second-factor policy. See [password login](docs/guides/authentication.md).
- Authorization: `auth.NewCapability(permission, effect)` declares a permission and the access scope of the same name once, and `http.Holds(capability, ...)` requires both for each one named. `AccessScope.WithEffect` classifies a scope as reading, exporting or writing; stored grants and the wire are unchanged. `appstest.AssertWriteScopes` fails when a guarded write route can be reached without a write scope. See [access scopes](docs/guides/access-scopes.md).
- Services: `services.rate_limits` and `services.lockouts` configure one memory or Redis store each, read with `s.RateLimits()` and `s.Lockouts()`. Redis keys equal those of the declared stores, so an application can switch without losing counters. `application.Service(key, construct, requires...)` declares a service with one constructor.
- Localization: `//anvil:message keys=a,b` declares messages that share one argument struct, with a closed key type. `i18n.CheckComplete` reports missing and undeclared translations, and `manifest.Sources.RequireFieldLabels` refuses a validated request field without a label. `message.FormatRequest` and `Catalog.RequestLabel` use the request's locale. See [localization](docs/guides/localization.md).
- Logging: a sink accepts `format = "json"` (the default, unchanged) or `"text"`. `log.statements.enabled` logs SQL text, duration, rows and correlation, never arguments, and is refused outside `development` and `testing`. Repeated-statement detection also covers job attempts (`worker.statement_detector`) and scheduled runs (`scheduler.statement_detector`). See [logging](docs/guides/logging.md).
- Tools: `anvil make relation Order.Buyer --belongs-to User --key BuyerID` adds a relation field and its `OrderLinks` entry after type-checking the result. `anvil make endpoint --access guarded --actor User` writes a guarded route and handler.
- TypeScript: an entry whose operations name a scope or permission exports `operationRequirements` and `meetsRequirements` with literal-typed names, to decide what a UI shows. The server still authorizes. Other entries are byte-identical.
- Development: `http.DevProxyFallback` serves a frontend development server on loopback with the application's page data and keeps its hot-reload connection open. `devserver.Options.Commands` runs further commands of the server binary, such as a worker, and restarts them with it after each rebuild. An invalid provider ID is named in the build error.
- Documentation: [an index of every guide](docs/guides/README.md) as a learning path with short choices between similar features, a compiled example in `go doc` for each service family, and corrected factory documentation that named methods which do not exist.
- Checks: `make verify` is `make verify-source` followed by `make deploy-tools-check`, which now runs the deployment tools' test files several at a time. Tests run in batches of 32 packages, and slow tests that only waited run in parallel or on a virtual clock.
- Checks: source, compiler-message and real-editor tests no longer repeat under the race detector, which finds nothing in them. `make test` and `make fixture-check` run them, and `make fixture-check` also tests the deployment acceptance application.
- CI: the deployment host matrix runs for changes to the deployment tools, the acceptance application's own source or the workflow, not for Markdown or regenerated files. Each push to `main` keeps its own run.
- Tests: removed duplicates of a check that remains elsewhere, and history-only checks of migrations that are finished.
- Guides: corrected statements that no longer matched the source.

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
