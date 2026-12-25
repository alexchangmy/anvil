# Compatibility and rollout policy

This policy covers the Anvil public surface. Go source names and diagnostic
schemas are native contracts. Public releases follow the rollout rules below.

<a id="release-lines"></a>
## Release lines

Anvil is on the v0 line and has no stable line yet. A v0 release may remove,
rename or change a public declaration, a wire or persisted contract, a
configuration key or a command; each such change is listed in the changelog
with the `Breaking.` label and its replacement. The owner opens the stable line
with v1.0.0; from that release the rules below apply.

From v1.0.0, v1 is the stable line. Applications and plugins pin a v1 release.
Later v1 releases preserve handwritten code that relies on supported APIs and
behavior.

| Release | Contains |
| --- | --- |
| Patch, `v1.M.P` | Corrections only. |
| Minor, `v1.M.0` | Corrections and compatible additions. |
| Major, `v2.0.0` | Breaking changes, collected and released together with a migration guide. |

A v1 release does not:

- remove, rename or change the signature of an exported declaration of a
  non-`internal` package, or change generated output so that handwritten code
  using it stops compiling after regeneration;
- change a contract a retained peer depends on: the manifest version, the
  OpenAPI and TypeScript output of an unchanged declaration, the generated
  client's exported names, or the realtime protocol version;
- rename or remove a configuration key, a CLI command or a flag;
- make data written by an earlier v1 release unreadable;
- raise the deploy tools floor for hosts and clients
  (`minimum_host_generation` and `minimum_client_generation` in
  `tools/deploy/protocol.json`).

A minor release may add keywords to the OpenAPI document that state what the server
already enforces; its change note says so.

The tooling refuses a removed, renamed or re-signatured exported declaration
(`removal-on-stable-line`, `signature-change-on-stable-line`; see
[retired names](guides/developer-tooling-and-testing.md#retired-names)). A
signature covers the types of parameters and results (variadic included), type
parameters with their constraints, the type and tag of a field, the type of a
variable or constant, the receiver form of a method (value or pointer), the
complete method set of an interface and the underlying type of a defined type. The
tooling records those members also for the types of this module that an exported
signature names without exporting them (an unexported type, or a type of an
`internal` package), and every embedded field. An alias used to spell a type
inside a signature is not part of it. Changing a declaration from a type to an
alias, or moving a type that a signature names to another package (internal ones
included), changes the recorded text and is refused on a stable line. Parameter
names and type parameter names are not part of a signature. It does not cover
constant values, the order of struct fields or whether a struct stays comparable,
a declaration that exists on only some of the three platforms and is dropped from
one of them (the inventory is the union), behaviour, or wire shapes that Go types
do not express; those stay with review and the rules above.

A minor release may add an exported declaration, an optional configuration key,
a forward migration or a higher deploy tools generation. Its changelog entry
states the rollout step. A patch release adds none of these unless the
correction itself needs a forward migration, and then its entry says so.

### Corrections

A correction fixes behaviour that was wrong: lost or silently changed data, a
security exposure, unbounded work, or a result that contradicts its guide. A
correction may refuse input or a call that an earlier release accepted with a
wrong result. It ships in a patch or minor release. Its changelog entry starts
with `Input rejection.`, `Behaviour change.`, `Security fix.`, `Data-loss fix.`
or `Blocked server fix.`, and names what is refused and what to use instead. A
step that a project has to take starts with `Upgrade step.`. All of these stand
in the [list that `anvil upgrade` prints](release-checklist.md#changelog-section).
A correction never removes a declaration. On the v0 line, a breaking change starts with
`Breaking.` and names what changed and its replacement.

### Development and support

- `main` carries the v0 line until v1.0.0, and then carries the v1 line while
  every change on it is compatible.
- The owner opens the next major line; a breaking change waits for that. When
  it opens, `release/v1` is branched from the newest v1 tag, the module path on
  `main` becomes `github.com/alexchangmy/anvil/v2`, and candidates are
  tagged `v2.0.0-rc.N`. The release baselines are recorded only at the final
  v2.0.0. From the opening on, `release/v1` receives corrections only, each
  landed on `main` first.
- A line has one spelling for each capability. A major release removes what it
  replaces; no deprecated alias ships beside its replacement. The
  [retired-names ledger](../internal/retirement/denied.json) records the
  replacement of each removed name.
- On v0, the newest v0 release receives corrections. Once v1.0.0 opens, the
  newest v1 release receives corrections, and after v2.0.0, v1 receives
  security and data-loss corrections for 90 days.

The retired-names check enforces the rule for removals and renames: once the
recorded release is v1 or later and the module path serves its major, a removed
exported name fails the check whether or not the ledger names it, and so does a
changed recorded signature of a name that remains. What the signature leaves out
(see above) is not checked by that tool; the independent consumer fixtures
compile against the public API, and a change that makes them edit a call is a
breaking change.

## Strict HTTP error presentation

Default-only applications emit manifest version 14 and omit `error_presentation`
on default operations. An operation opting into a scope policy adds only
`error_presentation` on the wire (`ErrorVariants` is computed in memory and
tagged `json:"-"`, so a manifest carrying `error_variants` is rejected as an
unknown field); manifest decoding validates the declared shape, applicable
mappings, error catalogue and budgets.

1. Keep the server, manifest, OpenAPI document and generated client entries
   aligned, including their shared runtimes. When opting an operation into a
   scope error policy, update clients alongside the server and direct staged
   cohorts to matching servers. Retain the matching server, client and artifacts
   together for rollback: rolling back only the server can send a default error
   body whose status and code pair a strict client rejects.
2. Idempotency keys and stored success bytes keep their format and fingerprint.
   Tightening a success-response budget separately can prevent replay of a
   retained result; keep readers capable of restoring retained successes through
   their retention period.

Adding a framework failure class breaks the exhaustive policies of opted-in
applications. Ship that change as a breaking change
([release lines](#release-lines)), name the new class in the upgrade note, and require an explicit
source mapping before router assembly succeeds. For example,
`scope service: missing failure mapping for unsupported_media_type` identifies
the scope and the mapping its application must add.
[Scope error policies](guides/http-application-errors.md#recipe-strict-error-policy)

## Resumable realtime subscriptions — protocol 2, manifest 14

Realtime uses protocol 2 (`anvil.v2`) for every application with realtime
channels, whether or not a channel declares history.

- `websocket.ProtocolVersion` is 2 and `websocket.Subprotocol` is `anvil.v2`. A
  frame with another protocol version gets `unsupported_version`, and an upgrade
  that does not offer `anvil.v2` gets 400. A browser tab holding a client bundle
  for another protocol version cannot connect until it reloads the regenerated
  bundle.
- `subscribe` may carry `resume` (valid only on subscribe, never with `replay`).
  `subscribed` always carries `status` (`fresh`, `resumed` or `resync`) and, on a
  channel with history whose scope has at least one retained event, `head`
  (omitted when the scope has no retained event). `resync` is a response type
  described by `responses.resync` and `subscription_statuses`
  (`websocket.ProtocolResponses.Resync`, `websocket.ProtocolInfo.SubscriptionStatuses`).
  `websocket/testdata/protocol-v2.json` records the wire conversation.
- **Manifest version 14** carries realtime protocol 2; manifest decoders reject
  any other manifest version.
- The generated TypeScript `subscribe()` resolves `{ status, members }` (a channel
  without history) or `{ status, head, members }` (a channel with history).
  `SubscribeOptions` is `{ signal }`; `replay` and `resume` exist only on
  channels with history (`RealtimeResumableSubscribeOptions`, never both) and are
  a compile error elsewhere. An event handler of a channel with history returns a
  promise that covers all of its work and must be idempotent: resolving early
  advances the resume position (`lastCompleted`), so a disconnect before
  unfinished work completes can skip that event. For channels with history, use
  `followRealtime` or await `syncToken()` before loading state and call
  `synced(token)` afterward (publishing after commit and reading from the
  primary so the load reflects at least the answered `head`). Exports include
  `followRealtime`, `RealtimeResumePosition`, `RealtimeSyncToken`,
  `RealtimeSubscriptionStatus`, `RealtimeUnsyncedReason`,
  `RealtimeResumableHandle`, `Realtime.closed`, and handle members `position`,
  `isSynced`, `syncToken`, `settled`, `synced` and `onUnsynced` on channels with
  history.
- `websocket.ClusterBackend` uses `WebSocketPublish`, `WebSocketHistory` (taking
  `HistoryRequest` and returning `HistoryResult`), `websocket.NewClusterKey`
  (with a `history` flag), and `websocket.NotApplied` for definite adapter
  refusals. `redis.WebSocketBackend` is the framework adapter.
- History is per scope: a room and the whole channel each keep their own events
  within `ReplayConfig`. A replay that does not fit the connection's queue or
  byte budget answers `resync` instead of disconnecting the consumer. A replayed
  event can repeat an event the connection already received (after a resubscribe,
  or a broadcast first received through another room), so handlers are
  idempotent.
- `MaxHistoryScopes` (default 1,024, 1 to 262,144) and `MaxHistoryBytes`
  (default 256 MiB, 1 MiB to 64 GiB) on `websocket.Config` and
  `websocket.ClusterConfig` (generated keys `realtime.config.max_history_scopes`,
  `realtime.config.max_history_bytes`, `cluster.max_history_scopes` and
  `cluster.max_history_bytes`) bound history memory. The estimate multiplies the
  sum of the per-channel costs by `MaxHistoryScopes`: each history channel costs
  `Bytes + 512 x Messages + 1 KiB` per scope for Redis or
  `2 x Bytes + 512 x Messages + 1 KiB` for a local hub. Construction refuses a
  registry whose worst case exceeds `MaxHistoryBytes` and refuses zero values on
  struct literals (start from `DefaultConfig` or `DefaultClusterConfig`, or use
  a configured application). A local hub reads `Config`'s pair; a distributed
  hub and a publisher read `ClusterConfig`'s pair and range-check `Config`'s.
- Redis: a namespace whose registry has a channel with history uses layout 2
  (per-scope keys, an `epoch` key and a `layout` field in its five-field
  metadata) and requires Redis 7 and `publish` on the namespace's fan-out
  channel, beside `multi exec discard del eval evalsha`; the deploy tools grant
  all of them. A namespace without a channel
  with history uses four metadata fields, omits `layout`, and does not run the
  Redis `publish` ACL check. The namespace policy fingerprint includes every
  channel's settings (including `ReplayConfig`) and cluster limits, so changing
  an existing channel's replay configuration or TTL in a rolling deployment also
  returns `PolicyConflict`; the overall scope cap and byte budget can change
  without a namespace cutover. Changing the policy, adding a namespace's first
  history channel, or removing its last requires deploying under a new realtime
  namespace (switching publishers together with the hubs) or stopping every hub
  and publisher sharing the namespace and waiting for its metadata to expire
  (the larger of twice the connection TTL and the longest replay TTL). Since
  v0.4.1 a new hub waits for that itself, for up to twice its connection TTL, and
  then fails to start with `PolicyConflict`. When adding history, ensure Redis 7,
  the `publish` grant, and history limits first.

A Redis restart, `SCRIPT FLUSH` and a release that changes the websocket script
can discard retained history or live chain state; any `resume` whose cursor is
no longer retained answers `resync` on every request until the client reloads
fresh state; see the
[distributed guide](guides/websocket-distributed.md#restarts-and-script-cache).

## Generated model declarations

Concrete table-backed models with constant table names use one declaration:
`//anvil:model table=users var=Users key=ID` on the struct, with `anvil` field
tags. Generation emits the table type, binding and identity block. Applications,
shipped stores and non-test consumer fixtures use these generated declarations.
The field/query/write APIs remain typed ORM APIs; this does not restore the
retired generated query or draft APIs. Row projections remain handwritten.

This is a source and gate compatibility change. `anvil models check` rejects
handwritten constant-table declarations for concrete models outside the ORM tree
and test files. Generic model builders and runtime-computed names remain outside
the directive. There is no exemption flag or comment. Consumers that already use
DTO or enum generation must also generate their model declarations.

### Keep declarations current

A structural field edit fails compilation at the generated shape assertion.
An `anvil` tag edit fails declaration validation with
`model changed since generation; run anvil generate`. The fingerprint covers
ordered field names and exact `anvil` tags, including ignored fields, once at
declaration time. Directive comments require `anvil generate --check` because
reflection cannot see comments. See [staleness](guides/model-declarations.md#stale-declarations).

## Pinned documentation

Use `go tool anvil docs check` from the application's matching framework pin
to validate guide names, explicit anchors and `Anvil guides:` references.
An unsupported command must fail the verifier.

Each API release ships its matching guides and retirement rules. Guide names and
explicit anchor IDs are reference contracts. Preserve an ID when its heading
moves or changes. Removing or renaming a referenced page or ID requires a
documented transition, with a redirect link at the old owner when practical.
Corrections ship in a new minor or patch release, never by changing a published
tag or overwriting module-cache documentation.

Framework documentation checks require explicit targets for local `agent-entry`
and `recipe-*` fragments. Agent entry navigation uses only those anchors. Other
local Markdown fragments can match an explicit ID or a supported heading slug.
Application `Anvil guides:` references validate every supplied fragment against
explicit IDs in the selected release, without inferring heading slugs. Rendered
recipes ship in that release and remain readable without fixture sources or
TypeScript tools.
The pinned tool must match both the effective module path and version, including
versioned replacements; an equal version on a different module is not a match.

Diagnostics include replacements recorded in the
[retired-names ledger](../internal/retirement/denied.json), or state that none is
recorded. Replacement metadata adds no retirement-name, arity or chain rule.

`go tool anvil docs check` reads each active document (`AGENTS.md` files and
`.claude/skills` Markdown) with the shared Goldmark CommonMark reader. A path
component starting with `.env` or a symlink is refused unread, retired names inside
HTML comments are not reported, and `Anvil guides:` declarations are read from
paragraph text (including list items and quotes), not from indented or raw HTML
blocks. The [developer-tooling guide](guides/developer-tooling-and-testing.md#document-limits)
owns the size and shape limits and the [dependency review](dependency-review.md)
records the reader's role.

The framework's own guides, `AGENTS.md` files and skills additionally require
compiled-source bindings, supported fence tags and fenced code instead of indented
blocks or HTML `pre`/`code` elements, and reject a bare retired name in a
code span when no current top-level export of any importable package has that name
(the message names the retired members it matches and asks for the qualified name).
Framework documents are limited to 512 KiB each, except `CHANGELOG.md` at 1.5 MiB.

An application's documents satisfy the binding, tag and block rules against the
application's own code; see [Application documents](#application-documents).

Review reference diagnostics alongside runtime and generator changes during an
upgrade. A rollback must restore compatible application references and workflow
instructions if the earlier pin lacks the checker or newer anchors. No separate
skill version or copied framework teaching is installed. These checks change no
runtime, wire, persisted-data, or generated-client format. The
[developer-tooling guide](guides/developer-tooling-and-testing.md#pinned-documentation-checks)
owns the grammar, offline lookup, scan scope, and command instructions.

<a id="application-documents"></a>

## Application documents bind to the application's own code

`go tool anvil docs check` checks application `AGENTS.md` files and
`.claude/skills` Markdown against the binding rules. To inspect rendered examples
after repinning, run `go tool anvil docs render --check --dir .`.
The documents must satisfy these rules.

- every `go`, `typescript` and `tsx` fence is preceded by a
  `<!-- compiled-source: path#region -->` directive and equals that region of a
  handwritten file under `internal/`, `cmd/` or `examples/` (Go) or `web/` or
  `client/tests/` (TypeScript and TSX); generated files, `*.d.ts`, the directories
  `testdata`, `deploy`, `config`, `build`, `dist`, `generated`, `vendor`,
  `node_modules` and any whose name starts with a dot, nested modules, paths through
  a symlink and TypeScript files with `@ts-nocheck` are refused (directory and `.env`
  names compare without regard to case), and a test file (`_test.go`, `*.test.ts(x)`,
  `*.spec.ts(x)`, any TypeScript file below a `tests` directory) is bindable only from
  the `testing` skill;
- a Go source is a file of a package of the module that the default build compiles;
- every fence carries a tag of the closed list (`go`, `typescript`, `tsx`, `sh`, `toml`,
  `json`, `sql`, `text`, `ini`, `markdown`, `yaml`, `makefile`), and a `text` or
  `markdown` fence holds no code that looks executable;
- the documents contain no indented code block and no HTML `pre` or `code` element;
- the size and shape limits above hold;
- a skill with a `worked-example` app-owned region holds a bound block with a line of
  code there, or exactly the explicit statement and an `Anvil guides:` line of the
  guide's rule, never an empty, comment-only or vague region.

Quoted code that is not a binding (a route sketch, a directory tree whose text looks
like a call) becomes prose, an `sh` or `json` fence, or a bound region. `go tool anvil
docs render --dir .` writes bound blocks from their sources (all or nothing: it
writes nothing while any document has another binding finding), `docs render --check`
compares, and `docs bindings --language typescript --dir .` lists the TypeScript files
an application's own convention test asserts are type-checked. The checks apply to documentation. The
[developer-tooling guide](guides/developer-tooling-and-testing.md#recipe-application-documents)
owns the grammar.

## Modules and public Go APIs

Root `go.mod` owns the supported Go requirement. All fixtures and development
modules use that requirement; release tools read it rather than pinning a second
SDK. Public Go packages, generated consumer APIs and observable behavior form the
release surface. `internal` packages are implementation details. Exported structs
should be initialized by named fields or provided constructors so additive fields
do not force positional-literal changes.

[Release lines](#release-lines) states what a patch, minor and major release may
contain. A breaking source change requires the next Go major module path and a
migration guide.

Pin the framework version in each application and plugin. Run generation with
that same version and keep generated outputs together with their ownership
manifests. Changes to binary ownership, native field capabilities, query
scopes or method signatures require regeneration and consumer compilation. A
successful runtime codec test alone does not establish declaration support.
Do not combine a newer generator with an older runtime by accident. Enum cases
are the exported typed constants declared as values; aliases of another case are
not cases. An unexported constant with its own value fails generation instead of
being silently dropped: export it to include it as a case, or mark it
`//anvil:ignore` to exclude it deliberately.

Plugin release versions and framework compatibility requirements use the existing
typed [plugin manifest](../plugin/manifest/manifest.go). Its `FrameworkVersion`
identifies the plugin API contract independently of Go's SDK version or an
application payload version. Change it deliberately when that compatibility
surface changes and verify base/dependent/consumer resolution together. It is
not inferred from a synthetic packaging candidate version.

## Persisted and transport formats

| Contract | Rollout rule |
| --- | --- |
| Generator ownership/journal format | Use its existing versioned decoder and recovery rules. Keep manifests with owned output; never overwrite unknown ownership. |
| Public contract manifest/OpenAPI/TypeScript | Export from the registered descriptors, regenerate adapters together, and validate old/new clients against the server. Strict decoders can reject additive fields. Generated TypeScript clients decode responses and events tolerantly by default (`strictResponses`/`strictEvents` restore strict decoding); schema names no longer carry hash suffixes, so regenerate clients and update imports of renamed types together. |
| Standalone JSON Schema | Additive: `openapi.JSONSchema` renders one `contract.Schema` as a Draft 2020-12 JSON Schema document with reachable `$defs` and validates declared label keys through the shared `label-untranslated` rule without embedding catalog definitions. Existing manifest, OpenAPI and TypeScript outputs are unchanged. |
| WebSocket protocol | Retain the declared protocol version and frozen transport fixtures. A version change requires explicit negotiation/migration; do not silently reinterpret messages. Handshake tickets are an additive opt-in: frames are unchanged by them, the exported protocol description gains `ticket_subprotocol_prefix`, and hubs without `WithTickets` reject a ticket with 401. Ticket issuance needs the token migration `000004_create_tickets`. |
| Job payload `Version` | Keep handlers for retained producer versions until queued, delayed, retried and workflow work has drained or been deliberately migrated. |
| Job envelope transport version | Format 3 (`jobs.CurrentEnvelopeVersion`) is the only accepted and emitted format; trace is optional. See [job trace envelopes](guides/job-trace-rollout.md). |
| WebSocket history layout | An application with a channel that declares history stores per-scope history in Redis layout 2 (five metadata fields, including `layout`); a namespace without history channels stores four metadata fields and omits `layout`. Two configurations with different layouts sharing one namespace refuse each other without writing, with `PolicyConflict` naming the layout (before v0.4.1, a history-disabled process reading layout-2 metadata returned `fault.Invalid` with `stored Redis WebSocket state is corrupt`). Deploy under a new realtime namespace or stop processes using the namespace and wait for its metadata to expire. See [resumable subscriptions](#resumable-realtime-subscriptions--protocol-2-manifest-14). |
| WebSocket cluster policy | The namespace policy fingerprint includes cluster limits such as `MaxConnections` (default 65,536). During a rolling upgrade, pin the previous value on new processes or deploy the new release under a new realtime namespace; mixed fingerprints are rejected as `PolicyConflict`. The fan-out envelope carries a publication's excluded connection (`RelayToOthers`, `ExceptConnection`). A hub drops a single foreign-version or foreign-policy envelope without affecting live streams; an unreadable current-version envelope triggers `lostFrame`, unanchoring every chain and resyncing every history subscription on that hub instead of stopping. |
| Redis cache entries | Tagged cache payloads store their snapshot fingerprint. Entries whose fingerprint does not match the current snapshot are misses: a tagged read deletes the obsolete entry immediately, and the next write replaces any unread one; deploy incompatible cache formats under a new cache namespace. |
| Redis rate-limit buckets | Fixed windows start at a per-key phase. A bucket that does not match the current shape is rejected without writes or automatic replacement; `Clear` is the explicit repair path for an owned address. See [Redis bucket validation and repair](guides/rate-limiting.md#redis-authority) and [typed namespaces](guides/rate-limiting.md). |
| Redis job queue storage layout | Layout 3 only; unsupported layouts fail closed without writes. Embedded envelopes, terminal workflow members in the independent finished index, and groups without string catch/finally fields are invalid. Quarantine and current sparse-field defaults remain. See [storage layout](guides/jobs-operations.md#redis-queue-storage-layout). |
| Deployment job commands | Register `jobs/command.Declaration` through the application CLI and resolve `services.Jobs`. |
| Infrastructure Redis inventory | Use `Plan.RedisKeys` for deployment ACL inventory. |
| Outbox records | Preserve captured bytes, IDs and destinations across retries. An ambiguous publish is reconciled using the same captured pending operation. |
| Deploy tools generation | `tools/deploy/protocol.json` owns the tool generation (20) and the floor for hosts and clients (20). A host below the floor is refused by `tools_upgrade_floor` and is recreated and recovered from backups; a client below the floor is refused by `client_too_old` and pins a current framework release. A deployment selection keeps its stored `minimum_generation` field, which only recovery compares with a generation (an archive whose stored value is above the host tools generation is refused with `host_upgrade_required`). |
| Application/database schema | Use reviewed forward migrations with compatible expansion/backfill before contraction. No automatic destructive synchronization or reset. Framework-owned migrations (sessions, tokens, outbox, idempotency, audit, settings/extensions, translations, countries, notifications, attachments, job archive, outbound webhooks, MFA, account challenges, PostgreSQL cache, persisted telemetry, inbound webhook and outbound HTTP captures) must be applied before the release that reads them serves traffic; application boot never applies them. A payload type of a JSON column is part of the schema although no migration names it: add a property as an optional one, and set it only in the release after ([steps](guides/json-models.md#recipe-change-stored-json)). Down migrations are optional and run only through `migrate rollback --step N --confirm`. `app.RunDatabaseCommand` keeps each schema target's history in `<schema>.schema_migrations`, as the PostgreSQL testkit does; it does not read history that a hand-built `DefaultPostgresConfig` runner wrote to `anvil_ops.schema_migrations`, so keep that runner for such a deployment. |
| Model extension slots | Native handles declare slot names explicitly; `DefineORMOwner` takes an owner name and `OwnerOptions.StorageModel`. Preserve both names before renaming a Go field or a table; otherwise existing translations, metadata and files are hidden, not deleted. `translations`, `metadata` and `attachments` `undeclared` commands report stored names no slot declares. |
| Encrypted model fields | Opt-in native encrypted-column declarations retain their concrete plaintext and ciphertext types. Keep every key that encrypted stored values in `Encryption.Previous`: removing it makes those rows unreadable. Values are bound to table, column and primary key, so renaming either or rewriting a key needs re-encryption. |
| Browser refresh cookies | Opt-in: `TokenCookieResponse`, `RefreshTokenCookie`, `RefreshTokenCookieLogout` and `ClearRefreshCookie` add a cookie transport beside the unchanged JSON transport for the same guard. Endpoint metadata, the manifest and OpenAPI gain an optional `refresh_cookie` description (with `optional` for a cookie logout); existing operations export as before. `Tokens.LogoutRefresh` requires the backend to implement `token.RefreshRevocationBackend`, which the PostgreSQL backend does; a custom backend without it fails with `fault.Invalid`. |
| Client message formatting | Additive: entries export `catalogTranslations`, `formatText`, `formatMessage`, `CatalogMessageKey` and `CatalogMessageArguments`. The last two names are reserved, so a schema with exactly that name receives a qualified TypeScript name. |
| Browser realtime connections | Additive: a client with channels exports `openRealtimeSocket`, `shareRealtime`, `RealtimeShare`, `RealtimeShareOptions`, `RealtimeFollower` and `RealtimeLiveHandle`. The four type names are reserved in every client, so a schema with exactly one of them receives a qualified TypeScript name. |
| Generated TypeScript layout | `contracts:export` publishes `<prefix>_runtime_anvil.gen.ts` and `<prefix>_runtime_realtime_anvil.gen.ts`. Commit and serve both with the client entry that imports them. Compare `manifestJSON` as parsed JSON. `typescript.Render` returns one self-contained module. `typescript.ExportCommand` accepts optional `Surface` values. |
| Per-guard token lifetimes | `token.New` and `application.NewTokenGuard` accept variadic `token.Option` values. A guard without a lifetime override issues with the store's lifetimes. Issued families retain their stored lifetimes. |
| Token refresh history | Refresh keeps the current and previous generation rows and moves older consumed refresh digests to `anvil_token_consumed_refreshes` for reuse detection. |

See [job trace rollout](guides/job-trace-rollout.md),
[client contracts](guides/client-contracts.md), [realtime](guides/websocket.md),
[plugins](guides/plugins.md) and [outbox](guides/outbox.md) for the actual typed
contracts and limits. Existing application-specific payload migrations remain the
application's responsibility; a framework upgrade cannot infer their meaning.

Adding a field, changing optional/null behavior, changing numeric representation,
renaming an operation or tightening validation can break a strict peer. Test both
directions with retained old fixtures before calling a change compatible. Keep
all readers compatible with retained data before enabling new writers. Rollback
must preserve a reader capable of consuming formats already written.

## Typed query compilation footprint

Handwritten typed tables use `orm/expr` for expressions and `orm/rows` for
projections, sets and CTEs. Use `expr.AsSelected(row)` for selection. Shared
lowering preserves bindings, hydration and lifecycle behavior without a parallel
query runtime. See [typed field computations](guides/typed-field-computations.md)
and [model projections](guides/model-projections.md).
The [build resources guide](guides/query-build-resources.md) states the
compile-footprint budgets; it does not describe a second supported runtime.

ORM columns are methodless. One package function per operation replaces their
operators, for example `orm.Eq(column, value)`. Query terminals and table operations are
also package functions, such as `orm.All(ctx, db, query)` and
`orm.Find(ctx, db, table, key)`. Expression and source APIs take the column
directly, such as `expr.Value(column)`. The old methods, per-kind operator names
and column adapters have no compatibility aliases; migrate callers together. Model, value, input and role
constraints remain concrete. Query chains, CASE builders and window builders remain methods; expression comparisons and ordering are package functions.

Cursor request contract IDs use the native ORM owner. Regenerate manifests,
OpenAPI and TypeScript together; cursor token encoding and model identity stay
unchanged.

A datatable is its columns plus its base source. The [datatable guide](guides/datatable.md)
teaches current column and source declarations. The
[retired-names ledger](../internal/retirement/denied.json) gives the replacement for
documented retired names.

## Operational behavior

Default-safe opt-ins remain explicit: incoming trusted trace context, outgoing
HTTP propagation, queued trace transport and read-pool routing. Replica reads do
not promise immediate visibility after primary commits. Use the primary executor
or actual transaction when the operation requires that visibility.

Maintenance stops admission while existing owners finish. A deadline bounds the
caller's wait; it does not prove a callback stopped or release its resources.
Do not turn a timeout into silent data loss or close a dependency under admitted
work. Use lifecycle state, owner `Done` signals and bounded diagnostics during
rolling termination. Operational additions preserve ordinary authentication,
permissions, redaction and typed identifiers.
