# Changelog

## v0.12.0 — 2026-12-30

One record is locked by its key with one short call. There is no migration, and the deploy tools are the same.

What needs a look before the upgrade:

Nothing.

ORM:

- `orm.RequireKeyLocked(ctx, tx, models.Users.Table, id)` reads one record by its key and holds the lock of `orm.Lock` until the transaction ends, or returns `database.NotFound`. It is `orm.RequireKey` for a record that the transaction is about to change, and it equals `orm.RequireLocked(ctx, tx, orm.Lock(models.Users.Query().Where(orm.Eq(models.Users.Key(), id))))`, which stays the form for any other filter, scope or lock strength.

## v0.11.0 — 2026-12-29

A route that is slow by design can stay out of the latency alert and keep its error reports. There is no migration, and the deploy tools are the same.

What needs a look before the upgrade:

Nothing.

Telemetry:

- `telemetry.RoutePolicy` has a new optional list, `LatencyExcludedRoutes`, for routes that are slow by design, such as a long-polling route that waits for an event. Only their durations are left out: of the latency rule, and of the P95 in `TrafficSummary` unless the read includes excluded routes. Their failures still count for the HTTP errors rule, their backend issues are collected, and a traffic read lists them. Until now a route could not be left out of the latency rule alone: `ExcludedRoutes` and `ExcludedPrefixes` also drop its error reports.
- An application that has such a route in `ExcludedRoutes` for that reason can move it to the new list. A route in both places is refused at `Build`. The configuration key is `features.telemetry.collector.routes.latency_excluded_routes`.

Library updates: smithy-go 1.32.1.

- It ends a data race between event streams of one AWS client. The framework uses no event stream.

## v0.10.3 — 2026-12-29

The libraries are up to date, among them a PostgreSQL driver with three security fixes, and an application that gives up its start says why. There is no migration and no new setting, and the deploy tools are the same.

What needs a look before the upgrade:

- **Upgrade step.** The PostgreSQL driver pgx 5.14.0 supports PostgreSQL 15 to 19 and no longer 14. Move a database that still runs 14 to a newer version first.

Corrections:

- An application that gives up its start because PostgreSQL or Redis is away always names the reason, such as "Redis is not reachable". When the last attempt began just before the end of the startup timeout, the error was now and then only "Redis operation failed" with a deadline.

Library updates: pgx 5.14.0, aws-sdk-go-v2 1.51.2 with `config` 1.34.3, `credentials` 1.22.3 and `service/s3` 1.119.3, smithy-go 1.32.0 and phonenumbers 2.1.3.

- pgx 5.14.0 closes three security reports (GHSA-w722-7wvf-5whx, GHSA-xj8m-whmx-jxhc and GHSA-6h54-xp68-7vc5). `database/postgres` was not affected: it offers no `verify-ca` mode, sends no argument through the simple protocol and has no `CopyFrom`. An application that imports pgx itself should read them.

## v0.10.2 — 2026-12-28

A command of the deploy tools that is cut off, for example because the server restarts, can be finished in four more cases. There is no migration and no new setting.

What needs a look before the upgrade:

- **Blocked server fix.** When the process ended while `ACTION=tools-apply` copied the templates of the new tools, `ACTION=upgrade-resume` answered `tools_version_conflict` each time, and the server refused every other change. The same happened to a repeated `make bootstrap` when the first tools of a new server were copied. Both now remove the half-written file and go on. A server that is already blocked finishes with the tools that it began with, so it needs one step by hand: delete the file `.<name>.<8 characters>` in `/usr/local/lib/anvil/tools/<digest>/server/templates`, and then repeat the command from the same Anvil version.
- **Blocked server fix.** When the process ended directly after `make bootstrap` had created the PostgreSQL cluster, or while a further try removed it, each further `make bootstrap` failed. The cluster was new and had never started. It is now removed completely and created again. One that has started is never touched, as before.
- **Upgrade step.** The deploy tools bundle changes, so run `ACTION=tools-plan` and `ACTION=tools-apply` on each server before its next deploy.

Corrections:

- `ACTION=backup-keys-rotate` and `ACTION=dns-token-rotate` that fail put back the last key that was proven. After an earlier attempt that was cut off they put back the key of that attempt, although nothing had proven it, and said that the previous one was restored. pgBackRest or Certbot then used a key that could be wrong. A DNS token from such an attempt counts as proven as soon as a test renewal of Certbot passes with it.
- A backup that was cut off left a readable copy of the instance's secrets, or of the backup keys, in a directory that only root can open. The next backup removes it.

## v0.10.1 — 2026-12-28

A client that starts a message and never finishes it no longer locks others out of a plain WebSocket server with a few bytes. There is no migration and no new setting.

What needs a look before the upgrade:

- **Security fix.** A plain WebSocket endpoint with `Backpressure` counted each arriving message in full, as `MaxMessageBytes`, against the bytes that all connections share. With messages of 1 MiB, 256 connections that each sent a few kilobytes of an unfinished message kept every other client out until `AssemblyTimeout`. The shared limits now count what arrived, plus at most 4 KiB for the part that comes next. Set `MaxTerminalBytes` too: without it each open connection still reserves a whole `MaxMessageBytes`, also when it sends nothing. A client that really sends most of a large message still holds what it sent, so check who a client is in the admission step, before the upgrade. A message can now end with 1013 when the shared limits are used up while it arrives, as it always could without `Backpressure`. The room in the message's own connection is still kept for all of it.

## v0.10.0 — 2026-12-28

One server can hold many more plain WebSocket connections, and the deploy tools can raise the number of connections that nginx accepts. There is no migration and no new required setting.

What needs a look before the upgrade:

- **Upgrade step.** The deploy tools bundle changes, so run `ACTION=tools-plan` and `ACTION=tools-apply` on each server before its next deploy.

Additions:

- `MaxTerminalBytes` in `plain.Limits` sets how many bytes an open connection reserves for its last message. Without it the reservation stays one whole `MaxMessageBytes`, so 255 idle connections of an endpoint with messages of 1 MiB and one message on its way used up the 256 MiB of the server, and `Send` returned `fault.Overloaded` on every plain endpoint. With 4 KiB, 250 connections reserve 1 MB. See [many connections](docs/guides/websocket-plain.md#size-many-connections).
- The server logs a warning at its start when the idle connections of a plain WebSocket endpoint do not fit its bytes before `MaxConnections` is reached, and names the endpoint and the number that fits. A second warning says when all endpoints together do not fit. The server starts as before.
- `ACTION=nginx-connections` raises the number of connections that each nginx worker accepts (768 on Ubuntu, two for each client that nginx passes on) and the number of files that it may open. It changes only these two numbers in `/etc/nginx/nginx.conf`, shows the change before it asks, never lowers a number, and succeeds only when the new workers run with it. From then on Ubuntu's automatic updates skip an update of nginx that brings another version of this file. See [the connections of nginx](docs/guides/deployment-host-services.md#connections-that-nginx-accepts).
- A `backup_stale` problem of the server report says so in its `detail` when the last backup is recent and only the configuration changed after it. The next backup clears it.

Corrections:

- A server whose deploy tools do not know an action yet answers `host_upgrade_required` and names the two commands. When only the tools of a newer release had the action, the answer was "server returned no valid JSON".
- `App.Start`, and `Run` and `RunKernels` with it, return the reason of a failed start also when their context ends at the same moment. They returned `context.Canceled` instead now and then, for example in a process or a test that stops because the application ended; only the log had the reason.

## v0.9.0 — 2026-12-27

Programs that are built with the framework are more than a fifth smaller, `anvil models check` finds an insert that forgets a required column, the labels of enums reach the browser without a list written by hand, and a foreign program on a server can run under a system account of its own. There is no migration and no new required setting.

What needs a look before the upgrade:

- **Upgrade step.** Run `anvil generate`, export the contracts again (`contracts:export`) and build the client. `anvil upgrade` does all three. Every generated model table changes. A table that an earlier release generated still works, but the program becomes smaller only when none of them is left.
- **Upgrade step.** The deploy tools bundle changes, so run `ACTION=tools-plan` and `ACTION=tools-apply` on each server before its next deploy.
- **Behaviour change.** In an application with a `Catalog`, the contract export adds each enum with declared labels that an exported type, a request parameter or a table filter uses. The generated constant of an added enum then has `labels`, and its `cases` keep the order of the Go constants; they were sorted by value. The manifest of a portal has only the enums that it uses. A label without a translation in one of the locales refuses the export with `[label-untranslated]`. Remove the definitions from `Sources.Enums` of `manifest.Build`, except those of enums that nothing exported uses, or that have no labels while a page needs their order. A test that counts the enums of the document needs a change. See [enum labels](docs/guides/client-contracts.md#recipe-enum-labels).
- **Behaviour change.** `anvil generate` and its `--check` refuse a `Mutate<Field>` or `Access<Name>` method that does not fit its model, for example because the field is misspelled. Until now the application refused to start. A generated table names its `Mutate` methods, so after you add one the build stops until you run `anvil generate`, and such a method can no longer use the table variable of its own model: the compiler reports an initialization cycle. See [mutators](docs/guides/model-mutators.md#declaration-validation).
- **Behaviour change.** After a rotation, `ReadFile` of the [log file controls](docs/guides/logging.md#authorized-log-file-controls) still accepts the ID that the active file had, and reads the archive that this file became. It answered `fault.Conflict`, so a page that followed the log lost the last records of the old file. `RotateFile`, `ClearFile` and `DeleteArchive` still refuse the old ID.
- **Behaviour change.** The phone number library has newer number data, so numbers of a few countries are accepted or refused differently.
- **Input rejection.** `anvil models check` reports an insert whose source shows that it omits a required field (`[insert-incomplete]`), because it fails each time it runs, and a row of a batch that omits one, because each insert with it fails. It reads `orm.Insert`, `InsertMany`, `InsertEach`, `CreateEach`, `Upsert` and `UpsertMany` with lists that are written at the call or built in local variables. It does not judge a list that comes from elsewhere, a model with hooks, observers or a second table declaration, or a lookup write such as `FirstOrCreate`. The last line of the command says how many inserts it compared. See [create and update](docs/guides/model-writes.md#recipe-write-models).

Additions:

- `"account": "separate"` gives a custom executable role of a feature instance a system account of its own. It is meant for a program of somebody else that accepts connections from outside, such as a media server. All roles of an instance ran under one account, so control over such a program also reached `app.env`, the database password, the storage keys and the uploads of the application. With its own account the program reads its configuration and copies of the secrets that it declares, and writes only to its own state directory. The release plan names a new account under `created_accounts`. A role that already runs can move to its own account when its state is `disposable`; it then starts without its earlier files. A role with a Unix socket or a shared directory cannot have one. See [a program under its own account](docs/guides/host-capabilities-declarations.md#a-program-under-its-own-account).
- `contract.Schema.LabeledEnums` returns the definitions of the labelled enums in a schema, for an application that builds its own document from schemas.

Smaller programs. The results are the same.

- The program of the starter application has 101 MB instead of 131, and 28 MB instead of 35 when it is compressed. Go's linker leaves out the methods that nothing calls, but only when no code looks up a method by a name that it computes. The framework did that for the mutators of each table, for encrypted columns and in the template of the maintenance page. Go's `text/template` and `html/template` do it too, so an application that uses one of them, also through `email.NewTemplate`, keeps the old size. See [mail with and without templates](docs/guides/email.md#typed-messages-and-templates).

Corrections:

- A process that was killed during an upload left the unfinished file in the staging directory of a local disk, where it counted against the staging limits until the application called `Prune`. The store removes such files at its start, and before it refuses a write for lack of staging room. A file that a writer in any process still holds is never touched. See [the local store](docs/guides/storage.md#local-managed-store).
- The context of a WebSocket operation ends before its answer goes out. A fast client could have the answer while a handler that kept the context could still use it.

Library updates: aws-sdk-go-v2 1.51.1 with `config` 1.34.2, `credentials` 1.22.2 and `service/s3` 1.119.2, smithy-go 1.31.2, go-redis 9.24.1, websocket 1.8.17, gav1d and vpx 0.4.1, phonenumbers 2.1.2, goldmark 1.8.8, `golang.org/x/crypto` 0.62.0, `x/image` 0.49.0, `x/net` 0.65.0 and `x/text` 0.45.0.

## v0.8.0 — 2026-12-27

Failures say what is wrong and where, an application gets through short outages of its database, Redis and network, and many things that every application wrote itself are part of the framework. One migration changes the indexes of the outbox. There is no new required setting.

What needs a look before the upgrade:

- **Security fix.** Deploy tools: a frontend package could change the Go program that runs on the server. The release build ran the `client` and `web` builds in the same folder and container as the Go build. A malicious or broken npm package could add a line to `cmd/artisan/main.go`, or change the shared Go cache, and the released program contained it although Git stayed clean. The frontends now build in a [container of their own](docs/guides/deployment.md#invocation), and the Go build takes only their output: `public/`, the private source maps of this version and new files below `client/` and `web/`. A frontend build is refused with `frontend_changed_sources` and the name of the file when it writes outside `client/`, `web/`, `public/` and `storage/`, or when it changes a committed file in `client/` or `web/` that the program embeds. In the second case, remove the output of the build from Git (`git rm --cached`) and let Git ignore it. Files below `public/` are always those of the build, also when the program embeds them. The build command of a [release artifact](docs/guides/host-capabilities-service-files.md) no longer finds the npm packages of `client/` and `web/`. The first release build compiles everything once.
- **Security fix.** Deploy tools: somebody who controlled an application could run code outside the sandbox of its service, because a helper of the tools loaded Python files from the home directory of the application's account. The helper starts in isolated mode now. After `ACTION=tools-apply`, look once for a folder `.local` in `/var/lib/anvil/apps/<name>/` on each server. Anvil creates none, so find out who did.
- **Security fix.** Deploy tools: the application could use the bucket or the access key of the backup repository for a disk of its own, so a compromised application could delete the backups of all applications on its server. Bootstrap, `ACTION=config` and `ACTION=backup-keys-rotate` refuse to add this now. A server that already works this way keeps working. Run `sudo anvil-host-report --pretty` after `ACTION=tools-apply`; when `problems` names `backup_key_shared` or `backup_bucket_shared`, follow [separate storage for backups](docs/guides/deployment-storage.md#separate-storage-for-backups).
- **Security fix.** Application code: when your application was copied from the Starter before the Starter got the state of v0.4.1 (22 December 2026), add `http.CredentialRequests()` to every `POST` route that accepts a password, such as those that create an account, change a password or reset one: `http.ConfigureRoute(route, http.Use(http.CredentialRequests()))`. Without it, such a route can accept a password over plain HTTP. See [password login](docs/guides/authentication.md#recipe-password-login).
- **Security fix.** Application code: in an application that was copied before the same date, the filters that a table remembers in the browser stayed when a session ended while no tab of the portal was open. The next account that signed in on that browser could see them. Take `TableMemory` and `createTableMemory` of `web/shared/datatable/table-source.ts`, and the lines of `web/portals/admin/src/App.tsx` that call `claim` and `forget`, from the current Starter.
- **Upgrade step.** Run `anvil generate`, export the contracts again (`contracts:export`) and build the client. The generated settings, the field selectors of `//anvil:query` structs, the TypeScript client and the OpenAPI document change, so their checks report a difference until then. Requests and answers keep their format: the export route of a table accepts one more optional field, `time_zone`, and a 413 for one part of a form can carry an issue. From this release on, `anvil upgrade` does these steps; to use it now, see [upgrade the framework](docs/guides/team-adoption.md#recipe-upgrade-framework).
- **Upgrade step.** The outbox gets the migration `000004_index_failed_messages`, and the ordinary migration command runs it. It drops one index and builds a small one in one transaction, so a failure leaves nothing behind and the next run starts again. Once it has run, a rollback to the release before is refused, as after every new migration. Whatever publishes or enqueues waits while the table is read once, about 0.1 seconds with 300,000 rows; for a very large table, the [outbox guide](docs/guides/outbox.md#explicit-framework-migrations) builds the index beforehand. When another transaction has used the table and is still open, they wait for it too; after 10 seconds the migration fails and they go on. An SQL statement of your own that filters `anvil_outbox` by `kind` loses the index `anvil_outbox_order` and needs one of its own.
- **Upgrade step.** The deploy tools bundle changes, so run `ACTION=tools-plan` and `ACTION=tools-apply` on each server before its next deploy. The plan names a new step, `port_reservation`, that restarts neither PostgreSQL nor Redis. Then run `ACTION=prepare make bootstrap` once for each standard instance: visitors see a small page during a restart, and no longer the "502 Bad Gateway" of nginx, only after that.
- **Behaviour change.** Generated client: only a 401 of the refresh route ends a session. Every other failed renewal of the access token, such as no network, a 502 during a restart, the maintenance mode or a rate limit, signed the person out in every tab. Now the call that needed the token rejects with that error (it resolved to `null`), and the next call asks the server again. An operation of a route without authentication is still sent, without a token. `restoreSession()` rejects too while the server gives no answer: show another try then, not the sign-in page. Tabs that were open before the deployment keep the old client until they are reloaded.
- **Behaviour change.** `APIError.retryAfterSeconds` has waits of up to 86,400 seconds; it was `undefined` above 300. Look at code that uses it as the delay of a timer.
- **Behaviour change.** Every generated client reserves four more type names, also without WebSocket channels: `RealtimeShare`, `RealtimeShareOptions`, `RealtimeFollower` and `RealtimeLiveHandle`. A schema with exactly one of these names gets a longer TypeScript name. An application whose channels keep history answers each resume with `resync` once after the upgrade; clients made with `followRealtime` load again by themselves.
- **Behaviour change.** The OpenAPI document gets keywords such as `maximum`, `maxLength` and `minItems` where a request has plain validation rules. They also stand beside a `$ref` that stood alone, and for a list or a map as `items` or `additionalProperties` with a schema. A test or a program that compares or decodes the document needs a look. In a project made from the Starter, that is `internal/attention/attention_contract_test.go`: declare `AdditionalProperties` as `any` and compare it with `false`. The server accepts and refuses the same requests.
- **Behaviour change.** A request that fails because the database cannot be reached answers 503 `unavailable` instead of 500 when the failed operation wrote nothing: it got no connection, its transaction was rolled back or never began, or the request is a GET or HEAD. A write outside a transaction that loses its connection keeps 500, because PostgreSQL may have run it. Only the failed operation counts, and a client may repeat a request after a 503. So a handler that committed something before returns an answer of its own, such as `http.InternalError.WithCause(err)`. Look also at monitors and client code that test for exactly 500, and at pages that explain each 503 of a route in words of their own, such as "not configured on this server".
- **Behaviour change.** `Outcome()` of a `*database.Error` is `NoCommit` and no longer `Unspecified` when an operation got no connection or its transaction never began, for example because the pool was full. Code that compares with `Unspecified` for this case must change.
- **Behaviour change.** A process that starts while Redis is away waits up to 15 seconds for it, as it already does for the database. It failed at once. That includes commands that need Redis. Set `startup_timeout = "0s"` on the Redis connection to fail at the first attempt.
- **Behaviour change.** The connection limits per client address of the realtime hub (`max_connections_per_ip`) and of plain sockets (`MaxConnectionsPerIP`) count IPv6 clients per /64 network, as rate limits and the login lockout already do. A subscriber usually controls all addresses of such a network and got a fresh allowance with each one. Everybody in one IPv6 network, such as an office, now shares the number, so raise a small limit.
- **Behaviour change.** Work under `Leases.With` ends when the last confirmed lease ends, not at the first failed renewal. Code that adds a grace time of its own after `With` has returned must drop or shorten it, because another process can hold the lease by then.
- **Behaviour change.** The log has new and changed records. An alarm that counts ERROR records can see `scheduler leadership lost` and `scheduler coordination failed` for the first time: they mean that no schedule runs in that process. Two WARN records can appear at each start. A scheduler process names the features with rows that only grow while `features.maintenance.enabled` is off. When it is `true`, the scheduler deletes old rows: read notifications after 90 days, published outbox rows and archived failed jobs after 30 days, unless you set another `retention`. Read the [housekeeping schedule](docs/guides/production-operations.md#housekeeping-schedule) before you turn it on, declare `application.PruneSessions(guard)` or `application.PruneTokens(guard)` for each guard, and switch off the single tasks that the application does itself. A worker says when it does not consume the default queue of its connection although a job or an event outbox sends work there: add the queue, or ignore the record when another worker consumes it. The texts of many start errors change, while codes, `errors.Is` and exit statuses stay the same; the Starter and projects made from it compare one in `TestRealtimeNamedRedisConnection`. The console commands of the framework write their times in the application's time zone, no longer in the zone of the machine. Backend issues of the developer pages get better names, so an open issue continues under a new name once.
- **Behaviour change.** `features.observability.error_log.dont_report_faults` matches more failures, because a diagnostic records more fault codes: those of an application's own `fault.New` and `fault.Wrap`, and a fault behind a driver error, such as `invalid` for a stored JSON value that does not fit its Go type. If you list a code there, check that no failure that you want to see has it.
- **Behaviour change.** `attachments.Manager.ReconcilePending(ctx, limit)` no longer lists uploads that only wait for their grace period, and one call can return more than `limit` results, about four times as many at most, because it also names each upload that it could not settle. A job that repeats until `len(results) < limit` still works; one that tests `== limit` must change.
- **Behaviour change.** `anvil routes check` and `anvil models check` do not prove any more that the project compiles. They fail on every syntax and type error, but a mistake that only the compiler finds, such as a function without a body, passes them now. When a script uses one of them as its only build step, add `go build ./...`. The gates of the Starter need no change.
- **Behaviour change.** `dbassert.RepeatedStatements(t, nil)` writes the application's log to the output of the test, redacted and from the info level up; it threw the log away, so a test that met a 500 showed nothing about the cause. Go shows it for a failing test, with `go test -v`, and for a benchmark. Pass `slog.DiscardHandler` for a test that wants no log.
- **Behaviour change.** Deploy tools: the HTTP role gets the soft Go memory limit `GOMEMLIMIT`, an eighth of the server's memory and at least 384 MiB. It refuses no request. An application that always holds more sets its own limit with `debug.SetMemoryLimit`. A new server with less than about 4.1 GiB of memory gets 105 PostgreSQL connections instead of 40 to 104; an existing one keeps its number until `ACTION=capacity make deploy`, which restarts PostgreSQL and is refused while a feature instance is on the server.
- **Input rejection.** The built-in rules on text refuse a NUL character (`\u0000` in JSON), on the server and in the generated client. PostgreSQL cannot store it, so the request ended as a 500 with an error record, also on public routes. The password rules still accept it, because a password is hashed. `NonBlank`, `NonEmpty`, `Required` and the locales that `translations.Options.Require` demands refuse a text that shows nothing, such as a zero-width space. One visible character is enough: emoji and Persian or Hindi words with joiners pass as before.
- **Input rejection.** `validation.Email` refuses an address with an invisible character that was pasted with it: its owner could not sign in with the address that the page showed. Everything else is accepted as before. The mailers accept less, for example no letters outside ASCII; the [validation guide](docs/guides/validation.md) has a rule for a field whose address receives mail.
- **Input rejection.** The declaration of an event topic refuses a payload type with a credential, such as `secret.String` or `password.Plaintext`, in a field that JSON writes, and an application with such a topic does not start. `encrypted.NewJSON` refuses such a value too. Both wrote the text `[REDACTED]` in its place and returned no error, so the credential was lost. Publish an ID and load the credential in the listener; for `encrypted.NewJSON` use a `string` field, because the whole value is encrypted.
- **Input rejection.** `anvil models check` reports a query builder call whose result is dropped (`[query-discarded]`). `q.Where(...)` returns a new query and leaves `q` as it is, so `if name != "" { q.Where(orm.Eq(Users.Name, name)) }` compiled and read the rows without the filter. Look at what the query is missing before you assign the result: a filter that starts to work changes which rows the code reads or writes. Test files are checked too.
- **Input rejection.** `anvil docs check` refuses a link in `AGENTS.md` or `.claude/skills` to the framework's documentation on GitHub that names another version or commit than the selected one. It called the documents valid while their link still led to the rules of an older release. Write the selected version in the link; `anvil upgrade` does it. A link to a branch, such as `main`, stays accepted.
- **Input rejection.** An uploaded JPEG with more than 100 scans and an XLSX import with more than 64 nested elements are refused. Encoders write about ten scans and spreadsheets nest about ten elements. Before, a JPEG of 44 KB kept the image engine busy for 4.9 seconds, and an XLSX of 68 KB took 2.2 GB of memory before it was refused as malformed.

Additions. For the browser:

- The generated TypeScript client reports the progress of an upload: pass `onUploadProgress: ({ sent, total }) => …` in the options of a call with a multipart body, a `Blob` or raw bytes. `fetch` does not say how much it has sent, so `fetchTransport` sends this one request with `XMLHttpRequest`. The answer, its limits, the errors, `signal`, the credentials and the renewal of an access token stay the same. See [upload progress](docs/guides/client-contracts.md#recipe-upload-progress).
- Every entry of the client has `isOperationError(operation, error)`. Only an entry with detailed errors or a strict error policy had it, and `error instanceof APIError` leaves the answer as `any`, so a misspelled member or a code that the operation never returns compiled. `Operations["pagesCreate"]["error"]` is the type of these errors in every entry. See [client narrowing](docs/guides/http-application-errors.md#recipe-client-narrowing).
- `openRealtimeSocket(url, ticket, signal)` opens the browser WebSocket for `createRealtime`; every project kept a copy of about 60 lines from the guide. `shareRealtime` owns one connection for all channels of a page that have neither history nor presence members: a component calls `live.follow({ channel, attach, onSubscribed, onDenied })` and gets the function that stops it. It opens with the first follower, closes five seconds after the last one, reconnects after a random, growing wait, and calls `onSubscribed` again, where the page reads its state. See [a shared connection for hints](docs/guides/client-contracts.md#recipe-realtime-share).
- `cursorQuery("ordersList", page.links.next)` turns the link of a cursor page into query fields of its operation, to spread over the filters of the page. See [cursor pagination](docs/guides/http-cursor-pagination.md).
- `matchLocale(tag)` returns the supported locale that the server selects for a tag of the browser, or `undefined`. See [localized clients](docs/guides/client-contracts.md#recipe-localized-client).
- An editor shows a doc comment on each method of the generated `API`: the HTTP method, the path, who may call it and the error codes that the application declares for it. A minified build does not contain it.

For HTTP, validation and tables:

- `http.RejectBody(ctx, field, spec, rejection)` refuses a value after validation, for example an email address that a unique constraint finds taken. It answers 422 with one issue at the path of the field, such as `/body/email`, so that a form shows it beside the input. The message of `validation.RejectWith` is in the language of the request. See [a refusal after validation](docs/guides/validation.md#recipe-reject-body-field).
- `anvil generate` writes `<Name>ValidationFields()` for a `//anvil:query` struct, as it does for request bodies, so rules for query and header values no longer repeat their names by hand.
- `datatable.Restrict(spec, read, export...)` declares a table together with the [capabilities](docs/guides/access-scopes.md#recipe-capabilities) that it needs, and its `Routes` method registers the routes with the rules that follow from them. An application wrote that check twice, and a capability that was forgotten in `Spec.Authorize` was missing wherever the table is used without its routes. A table with `Exports` and no export capability does not build. See [tables behind capabilities](docs/guides/datatable.md#recipe-restricted-table). `datatable.RoutesConfig.Authority` may be left out when the authority is the guard itself.
- The export of a table takes the time zone of the viewer, `time_zone` in `datatable.ExportRequest` and in the download link. The page shows date-times in the zone of the browser, but the XLSX file always used the time zone of the application (`time_zone`, UTC by default), so 1 December 00:30 in Kuala Lumpur was exported as 30 November 16:30. Without the field the file uses `Config.TimeZone` as before. See [datatables](docs/guides/datatable.md).
- `Collection.Accepts(ctx, manager, file)` of the attachments checks a file against the policy of a collection without storing it, as the generated slots could already. See [attachments](docs/guides/attachments.md).
- The OpenAPI document states the plain bounds of the validation rules as standard keywords, so Swagger UI and other generators see that a page size ends at 100. See [validation bounds in OpenAPI](docs/guides/client-contracts.md#recipe-openapi-bounds).
- `EventSink.Draining()` tells the producer of an event stream that the server starts to stop. A stream that stayed open held every restart until `ShutdownTimeout`. Select on the channel and return `nil`; the stream then ends normally. See [event streams](docs/guides/http-streams.md#server-sent-events).

For the database:

- [`rows.CountEach` and `rows.CountWhere`](docs/guides/query-recipes.md#recipe-several-counts) read several counts of one table with one statement. A page with nine numbers needed nine calls of `orm.Count`, whose results could contradict each other.
- [`Conflict.DoUpdateAssigned`](docs/guides/model-upserts.md#update-every-assigned-column) updates a conflicting row with every column that the insert assigns. `DoUpdate` needs each column a second time, and a column that was added only to the insert kept its old value on every later save.
- `orm.FindManyFrom(ctx, db, query, key, ids)` is `orm.FindMany` within a query: with deleted models, a filter or relations to load. See [model retrieval](docs/guides/model-retrieval.md#loading-by-key-and-bounded-reads).
- `orm.ContainsElement(column, element)` asks whether a JSON list in a column holds one element, for example `orm.ContainsElement(Admins.Permissions, PermissionManage)`. See [JSON models](docs/guides/json-models.md#whole-documents-and-containment).
- `value.ToOptional` and `value.ToNullable` convert between `value.Nullable` and `value.Optional`. See [typed values](docs/guides/typed-values.md#omission-zero-and-null).
- `services.database.slow_query_threshold` logs slow statements of every connection that has no threshold of its own, so one setting is enough for an application. The record of a slow statement now has `call_site`, the file and line of the application that started it. See [production diagnostics](docs/guides/production-diagnostics.md).
- The record of a failed statement names what PostgreSQL reported, such as `database_sqlstate` `42703` and `database_condition` `undefined_column`. It said only `query_failed`, also in the output of a test.

For files:

- `features.maintenance.attachments` runs the attachment sweep. It removes the files of uploads that were never published, of replaced or deleted attachments whose `cleanup_grace` has passed, and of those whose cleanup after the commit failed. Until now an application had to write a job, a schedule and their registration for that, or declare `application.PruneService` with `application.AttachmentKey`, which no guide showed; one that did neither kept these files forever. It is off until its own `interval` is set: enable `features.maintenance`, set `features.maintenance.attachments.interval`, for example to `"5m"`, and delete the job or the declaration. See the [housekeeping schedule](docs/guides/production-operations.md#housekeeping-schedule).
- `DiscardOnRollback(ctx, prepared, err)` on both slot handles, and `DiscardOnRollback(ctx, manager, prepared, err)` on a collection, ends a write that publishes a prepared upload. When a create failed after `PrepareFile`, for example because a name was taken, the uploaded file stayed on the disk until a sweep removed it. The call discards it when the error of the transaction shows that nothing was committed, keeps it after an unknown commit, and returns the error of the transaction. See [publication and recovery](docs/guides/attachments.md#recipe-publish-files).
- `storage.Disk.SaveFile` and `attachments.Collection.SaveFile` write a stored file to a local path, for a program such as ffmpeg. The file appears under its name only after its length and its stored checksum were verified, and a failed call leaves the earlier file as it was. A range, and an object whose metadata has no checksum, are checked for their length only; an attachment is always checked in full. See [storage](docs/guides/storage.md#save-an-object-into-a-local-file). `attachments.MaxReconcileBatch` names the largest `limit` of `ReconcilePending`.

For processes, logs and Redis:

- The scheduler logs its own trouble. A process that lost its leadership, or never got it because the lease backend refused, ran no schedule and logged nothing. It logs `scheduler leadership lost` or `scheduler coordination failed` with a redacted diagnostic, and `scheduler leadership restored` when it leads again. A run that a deploy, a stop or a lost leadership cancels is logged as `schedule invocation cancelled`; `catch_up=false` means that nothing runs that occurrence again. See [runtime and ownership](docs/guides/scheduler.md#runtime-and-ownership).
- A process warns at start when its worker does not consume the default queue of its connection although a job or an event outbox sends work there. The scheduler warns when `features.maintenance.enabled` is off while an enabled feature has a table that only grows, such as sessions, tokens or published outbox rows; a deployment without a scheduler process gets no warning, and nothing removes the rows there.
- `redis.Config.StartupTimeout` (`services.redis.connections.<name>.startup_timeout`, 15 seconds by default) is how long a start waits for Redis. Five starts that fail at once use up the restart limit of a deployed service in about 20 seconds, and then it stayed down after Redis was back. See [when Redis is away or restarts](docs/guides/redis.md#when-redis-is-away-or-restarts).
- The realtime hub says which connection limit refused a client: a log record with the setting and its value at most once a minute, counts in `websocket.Snapshot`, and the metric `anvil_realtime_refused_total{limit}`. The browser sees only a failed connection.
- A plain WebSocket tells the application why it ended: the error of `Read`, `Send`, `CloseWith` and `ExpireAfter` contains a `*plain.ClosedError` whose `Cause` is, for example, `plain.PeerClosed`, `plain.PongTimeout` or `plain.ServerStopping`. `plain.Limits.SendBackpressure` lets `Send` wait instead of returning `fault.Overloaded` while the queue is full, so an application needs no lock and no retry loop around it. `Send` still returns `fault.Overloaded` when `MaxTotalQueuedBytes`, which all connections of the endpoint share, is used up. `MaxQueuedBytes` must hold at least `InboundQueue` + 2 messages of `MaxMessageBytes`. See [plain WebSocket endpoints](docs/guides/websocket-plain.md).
- `logging.OpenFileReader(path)` reads the log file of another process and its archives, for example the worker's file on an operator page of the HTTP process. See [the log files of another process](docs/guides/logging.md#recipe-other-process-logs).
- The record `HTTP request completed` has the `error_code` of the framework's error response, such as `validation_failed`, and `reason` when a credential route did not arrive over HTTPS or a trusted proxy sent an unusable header. `http.server.access_log_actor` (off by default) adds the account that the request acted as; the log then holds personal data. See [access logging](docs/guides/application-bootstrap.md#access-logging-and-completion-hooks).
- `http.failure_text.enabled` covers the failed job attempts of a worker and failed scheduled runs too. It is still refused in every environment except `development` and `testing`.
- `application.CatalogDeclarations` returns the `FeatureDeclarations` for translations in more than one tree; projects made from the Starter have a copy of it. See [several trees](docs/guides/localization.md#recipe-catalog-trees). `Settings.RealtimeConnection()` returns the settings of the connection that realtime uses.

For development and tests:

- `anvil upgrade <version>` moves an application to a release and does the work that follows from it: `go.mod`, `go mod tidy`, generated code, `models check`, `routes check`, the client contracts and the build of the client, the guide links and the rendered documents. These were about twelve commands in a fixed order. It stops at the first failure, and the same command goes on after the correction. It never commits. At the end it prints what needs a look from the changelog of every release in between, and whether the deploy tools changed. See [upgrade the framework](docs/guides/team-adoption.md#recipe-upgrade-framework).
- `testkit/schedule` runs schedules in a test at times the test chooses, through the production scheduler, without an application and without Redis. See [test a schedule at a chosen time](docs/guides/scheduler.md#recipe-test-schedule).
- `testkit/jobs.AwaitState` waits until a job that a running worker handles reaches a state, and names the state, the attempts and the reasons when it does not. `testkit.Eventually` waits for anything else and fails with the last error of its check. See [wait for background work](docs/guides/isolated-http-tests.md#recipe-wait).
- `testkit.HelperProcess` prepares a second process of the test program that runs one top-level test, for a console command, a signal or a crash.

Of the deploy tools:

- A feature instance can [replace its backup keys and age recipients](docs/guides/deployment-credentials.md#credential-replacement) with `ACTION=backup-keys-rotate` and `ACTION=backup-recipients-rotate`. Both were refused there, so a server with only feature instances could not replace a backup key that had leaked.
- `ACTION=report` has `host.database_connections`: the connections that PostgreSQL accepts, and those that the roles of all instances can open with the default pool. The review of `make bootstrap` warns when they can open more. Two instances on a server with 2 GiB could ask for 102 where PostgreSQL accepted 48.

Faster. The results are the same.

- `anvil routes check` and `anvil models check` do not compile the project any more. For the starter application, a check after an edit of a model and `go build ./...` takes 0.8 seconds instead of 8.4 and writes nothing to the Go build cache instead of 515 MB. With an empty cache it takes 22 seconds instead of 38. (Four processors.) See [the application gate](docs/guides/flat-routes.md#application-gate).
- A page that uses the generated client loads less. A bundler leaves out the texts of the contract that a browser never reads, unless the application uses `manifestJSON` or `contractMetadata()`. The first load of the starter application's user portal is 133.3 kB instead of 136.6 (brotli), that of the administrator portal 167.6 instead of 170.5. A contract with many translated messages shrinks more, in one application from 59.6 kB to 43.2.
- A large upload is no longer copied before it is stored. `PrepareFile`, `ReplaceFile` and `AddFile` of a policy above 64 MiB copied the file of the request and hashed it a second time. Storing 500 MiB on a local disk writes 500 MiB instead of 1,000 and took 0.76 seconds instead of 1.27 (Apple M4 Max with other work running, the median of nine runs).
- An empty poll of the outbox publisher sends two statements in its transaction instead of six, and `outbox failed` and `outbox requeue` use an index instead of reading the whole table. With a million messages, 10,000 of them failed, PostgreSQL reads 52 pages for a list of 50 instead of 18,290, and the indexes of the table take 88 MB instead of 161.
- A telemetry flush counts the stored metric rows only when it adds a new one, and the stored issues likewise. The count read the whole table while other processes waited for the same lock.
- An application that uses `database/orm` or `typescript` no longer compiles and links the code generator and Go's type checker, unless one of its plugins uses `plugin/assets` or `plugin/scaffold`. These are 30 packages less to compile for the starter application.

Corrections of the generated client:

- A page of a cursor list after the first one could not be opened: the client refused the request before it was sent (`missing_url_codec`), unless the application had registered a codec for the type of the cursor.
- An operation whose route declares no authentication also works in a browser that refuses its storage to the page. It was refused before it was sent (`Session coordination is unavailable`).
- `followRealtime` waits as long as a refused ticket or load asks for (`Retry-After`), up to a minute, because maintenance can announce hours and end sooner. It tried again after a quarter of a second at first, and each early attempt spent another call of the same rate limit. `createRealtime` closes a transport that negotiated another subprotocol itself.

Corrections of outages, clocks and stops:

- One failed renewal of a lease ended the work under it. When Redis was away for a second in that moment, the scheduler cancelled every running schedule, and `Leases.With`, a job with `jobs.WithoutOverlapping` and a cache fill were cancelled too, although the lease was still valid for almost twenty of its thirty seconds. A renewal is tried again while the last confirmed time lasts. The answer that another owner holds the lease still ends the work at once. See [validity and failure](docs/guides/leases.md#validity-and-failure). `lease.Manager.Close` reports a failed release only while that lease can still exist, and waits for a job that still holds an overlap lease.
- When the clock of a server was ahead and was corrected back, no schedule ran until the wrong time was reached. The scheduler follows a correction of a minute or more and logs `scheduler clock moved back` with the span of time that it leaves out, because the occurrences in it ran early. A schedule with catch-up goes by its stored position, the last occurrence that ran or was skipped, and `schedule cursor is ahead of the clock` names one that waits for it. When no position was stored, for example with the memory backend, it goes by what this process ran and leaves out the time from before this process led. See [missed occurrences](docs/guides/scheduler.md#missed-occurrences-and-capacity).
- An occurrence with catch-up and `WithoutOverlap` that came due while the lease backend was away for a moment was recorded as failed and never repeated. It waits for its lease, for about `OverlapTTL`, or `Timeout` when that is shorter.
- After a database outage the outbox publisher waited up to five minutes before it looked again. It waits at most 5 seconds, or `RetryDelay`, `PollInterval` or `MaxPollInterval` when one of them is longer.
- After a restart of Redis, each idle TLS connection of a process lost one command: a 503 at a sign-in, a lost lease, a job that was not fetched. The client replaces such a connection before it sends a command there.
- A release that adds, removes or changes a realtime channel starts at once after a clean stop of the previous one. It waited up to 60 seconds for the stored channel policy to expire, and with `Realtime.Shared` the whole site answered 502 meanwhile. After a release that was killed with open connections, the wait lasts until their leases end. A channel with history, and another server that still runs the old release, keep the wait. See the [release guide](docs/guides/deployment-releases.md).
- A response that `ShutdownTimeout` cuts always reaches the client as a broken one. In 9 of 750 tries a cut stream had looked complete.
- `http.statement_detector` no longer stops a worker or scheduler without HTTP that reads the same configuration file.
- An artisan command that Ctrl-C or SIGTERM ends no longer prints `context canceled` twice, as if it had failed. The exit code stays 130. `./artisan dev 2>&1 | head` ended `dev` at its next line but left the Vite servers running on their ports; the first line that finds no reader now stops them too.

Corrections of failure texts. None of these messages holds a credential or the text of a server. The only values of settings in them are the address of a listener and the selected name of a connection, store or disk:

- A mistake in the configuration is reported with its place. `adress` below `[http.server]` prints `unknown configuration field http.server.adress in configuration; did you mean http.server.address?`; it printed only `invalid TOML configuration in configuration`. A syntax error names the line and column, a wrong value the full name of its setting and what it accepts. A setting that selects a connection, store or disk without an entry names both: `services.coordination.redis selects "delivry", which is not in services.redis.connections`.
- A PostgreSQL or Redis connection that fails at start names its setting and the cause, such as `services.database.connections.primary.primary: the server refused the login (SQLSTATE 28P01); check user and password`. A stopped server, a wrong password and an unknown host all printed `database start primary: unavailable`. A failed Redis command names its cause too: not reachable, no free memory, read-only, a missing permission and others; the Redis driver no longer prints each failed connection beside the log.
- A refused endpoint or raw route names its method, path and ID; a duplicate ID and an ambiguous pattern name only the ID, as before. An HTTP listener that cannot start names its address, the setting and the reason, such as an address that is already in use.
- `cli.Report` prints the issues of rejected input below `validation failed`, one line for each, such as `/password: anvil.min_length - password must contain at least 12 characters.`
- `anvil generate` lists the type errors of a package together, up to 20, and tells why it cannot use an imported package and which function signature a `codec=` or `mutate=` needs. `anvil routes check` and `anvil models check` print all type errors of a package, not ten. The files that `anvil make` writes pass the comment rule of an application. The only prose comments left are those of a model's slot fields, which generation copies to the handles.
- The commands of the deploy tools name the missing or unknown field of a JSON declaration and the line and column of a syntax error, also in `config/deploy.toml`. A command that cannot reach the server says so, and that this request was not sent; it said that the outcome of the mutation is unknown.
- Backend issues of the developer pages were named after the outermost error type, such as `*fmt.wrapError`, so different failures of one route were one issue. The name is now the first type that is more than a wrapper, with the database code or the fault code: `*database.Error unique_violation`. Diagnostics no longer lose what is behind a driver error.
- A JSON column whose stored document does not fit its Go type failed with "invalid typed JSON value or schema". The error of a read of models names the column, such as `column users.settings`. For a missing or undeclared member or a wrong kind, every read names the place: `$.theme: expected a string`. An insert without a required column names the table too. An empty `orm.Or()` or `orm.And()` says that it needs a predicate and what to use for a dynamic list.

Other corrections:

- `http.TranslateErrors` also covers an error of the function that opens a download, an inline file or a stream; a missing record there was a 500.
- A file above `Multipart.FileBytes`, or a text or JSON part above `FieldBytes`, answers 413 with an issue that names its field, such as `/body/avatar`, while the whole request fits into `Multipart.Bytes` and the body limit. Keep both well above `FileBytes` when the form should name the file. See [resource limits](docs/guides/http-uploads.md#resource-limits).
- Locale matching uses the script that a region implies. With `zh-Hans` and `zh-Hant` supported, a browser with `zh-CN` or `zh-TW` got the default language, and with `zh` and `zh-Hant` a visitor from Taiwan got Simplified Chinese. Every tag that found a supported locale before still finds one.
- `temporal.Service.StartOfDay` failed for every instant of a day whose clock skips midnight, as in Cairo and Santiago when summer time starts. It returns the first instant of that day. On a day where midnight occurs twice it returns the earlier one.
- A connection that broke during a statement without arguments, at `BEGIN` or during a migration was reported as `query_failed`. It is `database.Unavailable`. When it broke while a migration was committed, the message says that the migration was applied completely or not at all, and to run `migrate up` again.
- An HTTP download of a stored file whose bytes no longer match its checksum could arrive as complete, with status 200: always from a local disk, and from S3 when all bytes had left before the comparison. The checksum is now compared before the last bytes are handed over, so the download of a damaged file breaks off.
- Attachment cleanup could stop for good: `ReconcilePending` always took the oldest uploads first, so as soon as `limit` of them could not be cleaned, nothing behind them was removed. It goes on behind such uploads and still reports each failure. Two sweeps at the same time no longer report an upload that the other one has settled as a failure.
- A process that was killed during an upload or the export of a table left its temporary files on the volume forever, up to 500 MiB for each large video. Only the files of an upload pool were removed at the next start. The next start now removes all files of processes that no longer exist. Upload directories that an earlier release left are removed by the first start that finds them unchanged for 24 hours.
- An application that registered `webhook/outbound.Module` did not start (`invalid resource cleanup`). It starts now.
- The worker logs `held by maintenance` once for each pause. While it drained it could repeat the record.

Corrections of the deploy tools:

- A deploy of a feature instance with a migration closed the site first and took the recovery point then, so the site stayed closed for the whole backup, and until somebody ran `ACTION=reconcile` when the backup storage did not answer. The recovery point comes first now, while every role runs. When it fails, the deploy ends with `failed` and the site stays open. No role can start by itself while the deploy of a feature instance runs, so a role that ends meanwhile, or that waits for its automatic restart when the recovery point begins, is started by the deploy with the new release; a deploy that fails before the stop names the role and asks for `ACTION=restart`. After the deploy the tools archive the keys and the deployment once more, so that the newest archive names the release that fits the migrated database; when only that upload fails, the deploy succeeds with the warning `key_archive_outdated`.
- A deploy or rollback of a feature instance that changes only some roles closed the site and ended with `readiness_failed` when an unchanged role failed during the last checks, because it starts no unchanged role. The instance then refused other operations until `ACTION=reconcile`. It ends with `stale_plan` now, before it stops anything; the next run sees the failed role and starts it.
- After a boot that started nothing, for example because nginx was not ready or an interrupted operation waited for `ACTION=reconcile`, a deploy of a feature instance that changes only some roles failed: with `admission_missing` each time until a plain `ACTION=restart`, or once with `readiness_failed`. It starts every role that should run now, and a role that you had stopped stays stopped. When you had stopped every role, `ACTION=down`, `ACTION=up` and `ACTION=config` with a service secret work too, and a command for one role names the step that comes first.
- When a service of the server started, stopped or restarted while a deploy command installed packages, the command failed with `package_service_changed`, and so did every following one until the server was rebooted. The command still fails once and names every service that changed; the next run goes on from the state it finds then. A running service that stopped, or one that failed, stays refused until it runs again or the server is rebooted, and a changed unit configuration until it is restored.
- The ports of PostgreSQL (55432) and Redis (56379) lie in the range from which Linux takes the port of an outgoing connection. When a connection inside the server held one of them while the service started, PostgreSQL ran without that address and Redis did not start. The tools reserve both ports in the kernel, and keep the reservations of every other program. When PostgreSQL does not listen on one of its addresses, the error is `postgres_port_unavailable` with the port and the command that corrects it; it was "restore credentials".
- While the application of a standard instance restarted, visitors got the "502 Bad Gateway" page of nginx until they loaded the page again themselves. They get status 503 with `Retry-After: 5` and a small page that tries again every 5 seconds. An answer of the application passes unchanged.
- Before a migration the tools took a new backup when the last one was more than 24 hours old, also when the daily backup was about to come. The limit is the one of the report: 24 hours and 40 minutes. `ACTION=config` of a feature instance keeps the record of its key archive. After a takeover of a feature instance with public listeners, the result named only the DNS records of the listeners, or no step when the tools manage these records. It begins with the step for the site's own domain now.
- CI: each job measures the package mirrors inside GitHub's data centres and takes the fastest, and the test servers of the deploy acceptance run no login prompt, because one that started ended those of the others.

Documentation:

- The guide [names you might guess](docs/guides/names-you-might-guess.md) answers a name from Laravel or Go that does not compile, such as `whereIn`, `findOrFail`, `value.Some`, `password.Check` or `Queue::fake`.
- New recipes: [change the shape of a stored document](docs/guides/json-models.md#recipe-change-stored-json), [rows per calendar day](docs/guides/query-recipes.md#recipe-rows-per-day), [delete rows without a related row](docs/guides/model-relationship-filters.md#recipe-delete-without-related), [lock, then check related rows](docs/guides/row-locking.md#recipe-lock-then-check), [refuse a stale edit](docs/guides/row-locking.md#recipe-refuse-stale-edit), [change a part of a setting](docs/guides/settings.md#recipe-change-settings), [keep two runs of one job apart](docs/guides/jobs.md#recipe-job-overlap), [run a job after another one](docs/guides/jobs.md#recipe-follow-up-job), [mark a row when its job failed for good](docs/guides/jobs.md#recipe-job-failed-for-good) and [send webhooks from a configured application](docs/guides/webhooks.md#recipe-webhook-sending).
- For servers: [what visitors see during each deploy command](docs/guides/deployment-releases.md#what-visitors-see-during-a-command), [how to plan a move to another server](docs/guides/deployment-recovery.md#plan-a-move), [who can delete the backups](docs/guides/deployment-backups.md#who-can-delete-the-backups), and [what projects on one server can do to each other](docs/guides/deployment-host-services.md#several-projects-on-one-server).
- Corrected statements: the default settings of `password.Config` bound the memory in use, not the Go heap, which can grow to about twice that; the console exits with 130 or 124 after a signal, not 0.
- The guides now also say: a filter on related rows such as `orm.Has` is judged as of the start of its statement; two calls of `orm.UpsertMany` that write the same keys in a different order can deadlock; only statements given `tx` belong to a transaction; `WithLockout` does not cover the question for the current password; `Daily`, `Weekly` and `Monthly` do not run on a day whose midnight is skipped; a typed endpoint has a payload limit of its own beside `http.BodyLimit`.
- `make docs-check` refuses a guide with Go examples that does not name the module path, and a recipe that the Agent entry of its guide does not link.

## v0.7.0 — 2026-12-24

Database reads, JSON and several other paths are several times faster, and an environment profile can declare public listeners of services that Anvil does not manage. There is no migration and no new required setting.

What needs a look before the upgrade:

- Run `anvil generate`, export the contracts again (`contracts:export`) and build the client. One comment in the generated settings and the generated TypeScript client change, so the checks of both report a difference until then. The wire format of the routes is the same.
- The deploy tools bundle changes, so run `ACTION=tools-plan` and `ACTION=tools-apply` on each server before its next deploy.
- A codec of an application must not change the [type map](docs/guides/postgresql.md#custom-postgresql-types) that pgx passes to it. A `runtime.Goexit` in code that it puts there can block the connection.

Additions:

- `password.TestParameters()` returns the lowest Argon2id cost (8 KiB, one pass, one lane) for the [tests of an application](docs/guides/password-hashing.md#recipe-test-hash-cost). `password.Config.Validate` accepts it only in a binary that `go test` built; every other program refuses it, and every other cost below the policy stays refused in tests too. Set it where a test application gets its password settings: with the race detector on an Apple Silicon Mac, a hash of the lowest ordinary cost (19 MiB, two passes) takes 182 ms, and one of the test cost 0.3 ms.
- An environment profile can declare public listeners of services that Anvil does not manage, such as a TURN server, an MQTT broker or a game server, in the optional `external_listeners` object. `ACTION=report` named each such TCP port as `unexpected_public_listener`, on a server with host features also each UDP port, and `complete` was never true there. It accepts a declared socket now while its transport, address and port match and only processes of the declared systemd service hold it. It still names an undeclared socket as before, and now also a declared port on which nothing listens (`external_listener_absent`) and one that another process holds (`external_listener_owner_unverified`). `host.network.external_listeners` lists the declared listeners with their state. Anvil does not start, stop, configure or firewall such a service. Update the tools on a server before its profile declares a listener. See [public listeners of other services](docs/guides/deployment-declarations.md#public-listeners-of-other-services).

Faster. The API and the results are the same, except where a line says otherwise. The times are those of one Apple M4 Max.

- Database reads are several times faster. The framework started up to two goroutines for each value of a row and for each bound argument, so that a panic or `runtime.Goexit` in a codec of an application cannot reach the driver. It started them for the built-in codecs too, which run no code of an application. Now only code of an application runs in a goroutine of its own, and the rows of one collection share it. With a local PostgreSQL, a typed query of 100 rows takes 0.22 ms instead of 2.1, one of 1,000 rows 1.2 ms instead of 17.6, an insert of 100 models that returns them 1.0 ms instead of 3.8, and the check of a request's bearer token 0.11 ms instead of 0.18. After a [query rewriter](docs/guides/postgresql.md#custom-postgresql-types) of an application (not `pgx.NamedArgs` or `pgx.StrictNamedArgs`) has run on a connection, reads on that connection are less than twice as fast as before.
- JSON of requests, responses, cached values, jobs and events is several times faster. The framework called a hook for every value and started goroutines for JSON methods, also for its own types. Now it looks at the type first: a value without such methods needs no hook, its own types need no goroutine, and only methods of an application, such as those of a generated enum, run in one. A type that holds an interface value, and cached data with a map that has string keys, still take the hook, and each `value.List` in them a goroutine. A list of 50 models is encoded in 0.10 ms instead of 0.50 and decoded in 0.17 ms instead of 0.82. A signed-in request that answers with 20 typed rows takes 68 µs instead of 146, without its database work, and starts two goroutines instead of 108. When a method of an application ends its goroutine (`runtime.Goexit`), the failure can now name the operation instead of the method, and the methods of the remaining elements are not called any more.
- `anvil models check` and `anvil routes check` read the packages of an application only once. Each takes 0.8 seconds instead of 2.3 for one application, with a fifth of the memory. The same analysis serves `anvil generate`.
- The outbox publisher stores all rows of a batch that it published at the same attempt with one statement: a batch of 16 takes 0.8 ms instead of 4.1 and one of 128 takes 3.6 ms instead of 30. These rows get the same `published_at`. When a claimed row has disappeared in the meantime, the batch still fails as a whole, now with a `conflict` instead of a `not_found`.
- `Client.Do` of an outbound HTTP client starts three goroutines, whatever the size of the response, instead of six to thirty: one of 256 KiB takes 0.13 ms instead of 0.15. `Stream` and `Download` start one more for the function that reads. A borrowed transport and a request body that an application opens still run in goroutines of their own, now one for all reads.
- Downloads from a storage disk read in one or two goroutines instead of two for every 32 KiB; one of 5 MB takes about as long as before. An upload writes its temporary file in pieces of 32 KiB instead of 4 KiB, so that receiving 5 MB takes 4.6 ms instead of 7.8; a local disk still needs most of the time to sync the stored object. `Disk.ReadBytes` allocates an object of up to 64 MiB once instead of about twice its size.
- The developer pages read the stored metrics faster (`telemetry.Reader`). With 324,000 metric rows, as thirty active routes leave behind in thirty days, the overview takes 5 ms instead of 27, the traffic of 15 minutes 7 ms instead of 25 and that of thirty days 0.25 s instead of 1.17.
- The generated TypeScript client reads JSON about twice as fast, both its own contract when a page starts and the answers of the server. On one application's administrator portal the contract takes 5.5 ms instead of 9.5, and an answer of 100 rows 0.14 ms instead of 0.27. It still refuses the same documents.
- An application with many tables and routes starts with less memory work, because they are no longer described completely to learn one fact about them: one application allocates 6.4 MB instead of 8.1 and starts in 5.3 ms instead of 6.4. A table export starts one goroutine instead of one for each row, and so do inserts and updates that return their rows. `GetMany` and `ForgetMany` of a cache, WebSocket frames and WebSocket broadcasts need half as many allocations or fewer, and an audit record starts no goroutine for a column with a built-in codec instead of one or two.

Corrections:

- JSON encoding called a method that only the pointer of a type has for a value in a map, when a nil pointer had come before it in the same place, such as the second element of a list and then the second member of the map. `encoding/json` does not call it there, and the framework does not any more.
- JSON encoding and decoding of a struct that embeds an unexported struct under a name of its own failed with "marshal JSON panicked" or "unmarshal JSON panicked". It works now for a type without interface values, and for cached data also without a map that has string keys.
- `anvil routes check` did not report a stage of a route builder that is nested in another call when the package knows `http` only through a helper package. It reports it, whichever packages it is asked to check.
- CI: the container and VM acceptance jobs take Ubuntu packages from the mirror inside GitHub's data centre and fall back to Ubuntu's own servers. A slow server made single jobs up to 15 minutes longer.
- CI: the `verify` job also runs `make verify-fixtures`, so a run with every gate has twenty jobs after `changes`, as many as GitHub runs at once. While no other run is active, its longest job does not wait for another one.
- CI: each job measures the package mirrors inside GitHub's data centres and takes the fastest. One job got 0.09 MB/s from the mirror that was named for its machine, and the server set-up under test ran into its time limit.
- CI: the test servers of the deploy acceptance share the terminal of their Docker engine. A login prompt that started on one server ended those of the others, and a package installation that ran there in that moment failed with `package_service_changed`. These servers run no login prompt any more.

## v0.6.2 — 2026-12-24

An open connection to any site on a server no longer makes a deploy fail. Corrections of the deploy tools only, on servers with host features: the Go packages, generated code and configuration keys are unchanged, and there is no migration. The deploy tools bundle changes, so run `ACTION=tools-plan` and `ACTION=tools-apply` on each server before its next deploy.

What needs a look before the upgrade:

- **Blocked server fix.** One open connection, such as a WebSocket or a large download, could block an instance. It could belong to any site of the same nginx, also to one that Anvil does not manage. A deploy, a rollback, a plain restart, `ACTION=config` or `stop`, and in some cases a restart of one role, `down` or `up`, then failed with `network_old_workers` after the application had been stopped, and `ACTION=reconcile` refused for the same reason until the connection ended. The first change of the nginx routes on a server and after each reboot failed with `nginx_baseline_unverified`, so a first deploy failed and an instance could stay down after a reboot. None of these operations waits for an open connection any more. A service behind nginx starts on a new private port, and no route that Anvil has seen since the last boot points to it. A server that the older tools left blocked is released by `ACTION=reconcile` after `ACTION=tools-apply`. See [open connections](docs/guides/host-capabilities-public-listeners.md#open-connections).
- **Behaviour change.** A plain `ACTION=restart` starts every role on a new private port and writes the service files of the instance again, as a deploy does. It used the same ports and files again, so a change that somebody had made in such a file by hand is gone now. Like a deploy it is refused before anything stops when the instance has no room for another runtime record (`network_inventory`).
- **Behaviour change.** When somebody added a systemd override to a service of the instance, for example with `systemctl edit`, a deploy, a rollback, `ACTION=config`, a restart or stop of one role, `down` and `up` stopped roles first and were refused then (`provision_conflict`). They are refused before anything stops, with the path of the override. A plain `ACTION=restart` accepted such an override and is refused too.
- **Behaviour change.** When a program, a mounted file or a configuration file of the release changed on disk after its deploy, an operation that would start a role with it is refused before anything stops (`service_executable`, `service_bundle`, `service_config_source`). So is an operation that would keep a role with a changed program running, and a changed mounted file also refuses `down` and the restart or stop of another role. Restore the file that the refusal names, or deploy a release that contains another version of it. These commands stopped roles first and failed then, or started the changed program. A plain `ACTION=stop` checks none of this.

Corrected behaviour:

- After an upgrade of the package that contains the program of a role, a plain `ACTION=restart` stopped the instance and could not start it again (`service_executable`). It starts the installed version. Until that restart, an operation that would keep the role running, such as a restart of another role, is refused before anything stops; it stopped its own roles first and failed then. See [operations](docs/guides/host-capabilities-operations.md).
- When an application has paused or resumed itself, the tools follow with `down` or `up` before the next command. When that was refused, for example because a program had changed on disk, `status`, `logs`, `stop` and the deploy that would correct it were refused with it. They work now, the next command tries again, and `status` names the cause as `maintenance_not_followed`. After another failed operation, such as the restart of one role, the tools did not follow the application and nothing said so. While other roles run, `status` names that too, with the command that ends it.
- When such a `down` was refused or interrupted just before its first stop, no later command repeated it, and roles kept running during the pause. The next command repeats it.
- When an application had resumed itself after `ACTION=down` and the next command stopped one role, the other paused roles stayed stopped until a plain restart, also after `ACTION=up`. The next `up` or `status` starts them.
- When an application had resumed itself after `ACTION=down`, a deploy that changed the number of copies could fail after its stop (`readiness_failed`): it did not start a paused role that the release does not change.
- When a role had changed the mode of its shared directory, a deploy of another release stopped every role and failed then (`shared_directory_owner`), and `ACTION=reconcile` was refused until somebody restored the mode. The deploy discards such a directory like any other. When an administrator has changed its owner, the deploy is refused before anything stops.
- After a first deploy that failed before it installed anything, `restart`, `stop`, `down` and `up` are refused with `no_release`, as `ACTION=config` already is. A `stop` succeeded there, and every later deploy was refused with `service_enablement`. On an instance in that state the next deploy ends `stopped`, and a plain `ACTION=restart` then starts the release. An instance on which the earlier tools ran `restart` there stays blocked (`operation_cleanup_evidence`) and has to be set up again.
- `ACTION=report` and `status` name `boot_closure_missing` and `boot_closure_stale` only while a role is enabled.
- `ACTION=report` named the socket on which the time service of Ubuntu (`systemd-timesyncd`) waits for an answer as `unexpected_public_listener`, when it ran in that moment. It proves the owner of such a socket now, as it does for the DHCP client.

## v0.6.1 — 2026-12-23

A deploy of an instance with host features and a release build finish sooner, and three corrections. No migration, no new configuration key and no change of generated code. The deploy tools bundle changes, so run `ACTION=tools-plan` and `ACTION=tools-apply` on each server before its next deploy.

Faster, with the same guarantees:

- Deploy tools: a deploy, a rollback, a restart, `ACTION=down` and `up`, a copy action and a boot of an instance with host features finish sooner, and its public side is closed for a shorter time. After the last roles started, the tools watched the whole running set for five seconds up to seven times in a row. They watch it once together with the last roles, require the same processes to be ready at every step of the opening, and watch it once more with the public side open. After a step that took longer than five seconds, such as issuing a certificate, they watch it again before the next step. A role that fails, restarts or is not ready at one of these checks is refused as before. On one Mac, with seven units in three start levels, a restart took 29 seconds instead of 63, `down` 14 instead of 35, `up` 17 instead of 43 and a change of the number of copies 20 to 25 instead of 46 to 52. An instance without host features is unchanged. See [how copies start](docs/guides/host-capabilities-copies.md).
- Deploy tools: a release build compiles as many packages at once as the Docker engine has CPUs, with one for each 2 GiB of its memory at most, instead of one at a time, and compresses the archive at gzip's normal level instead of its highest. The binaries stay the same byte for byte; an archive is about 0.4 percent larger. On a 16-core Mac the first compile of an application took 21 seconds instead of 51, and a repeated build of a small application 6 seconds instead of 9.

Corrected behaviour:

- On Linux, `Backend.Prune` of a local disk refused the current time as the cutoff with `storage_invalid`, because `time.Now()` is finer there than the framework's clock. Only a call that removes every unfinished upload up to now was affected.
- A rehearsal on a disposable container could fail at random, because PostgreSQL did not listen on `127.0.0.1` or Redis did not start: an outgoing connection held the port. The container reserves both ports in its kernel.
- A `GROUP BY`, `HAVING`, `ORDER BY` or `DISTINCT ON` list with more than 10,000 entries is refused at once. Such a statement was refused before too, but when its entries were also invalid, the error text first took gigabytes of memory.

## v0.6.0 — 2026-12-23

A deploy shows what each role answered to the start check. Only the deploy tools change: the Go packages, generated code and configuration keys are the same, and there is no migration. The deploy tools bundle changes, so run `ACTION=tools-plan` and `ACTION=tools-apply` on each server before its next deploy.

Addition:

- The result of a deploy, a rollback and `ACTION=config` lists under `start_check` each role that was asked, with `can_start`, `unsupported` or `skipped`. For a deploy or a rollback of a feature instance the review shows it, before you confirm. A check that every role passed left no trace before. The warnings stay as they are. See [start check](docs/guides/deployment-releases.md#start-check).

## v0.5.0 — 2026-12-23

A deploy asks every role whether it can start before it stops the running release, and a failed migration is named with its reason. No migration, no new configuration key and no change of generated code. The deploy tools bundle changes, so run `ACTION=tools-plan` and `ACTION=tools-apply` on each server before its next deploy.

What needs a look before the upgrade:

- **Blocked server fix.** On a standard instance, a deploy with a failed migration could not be settled: `ACTION=reconcile` refused as long as the migration was pending, and every other command waited for that reconcile. `ACTION=reconcile` starts the roles that ran before, with the release before, whatever the failed release left in the database, and runs no migration or seeder. Then deploy a corrected release. A server that the older tools left blocked is released the same way after `ACTION=tools-apply`. See [a failed migration or seeder](docs/guides/deployment-releases.md#a-failed-migration-or-seeder).
- **Behaviour change.** A deploy, a rollback and `ACTION=config` are refused with `role_start_refused`, and the running release keeps serving, when the `http`, `worker` or `scheduler` role cannot start. The error names the role and the reason. The tool learned this only after it had stopped the running release. An application that takes something exclusive while it is built, such as a lock file, an embedded database or a port, is refused while the running release holds it: take it when providers boot. See [the start check](docs/guides/deployment-releases.md#start-check).
- The check asks the program of the release. A release built with an earlier framework, or with its own console that does not declare its service commands with `AllowCheckStart`, is deployed without it, with the warning `start_check_unsupported`. A role that can need files of another role to start is not asked, with the warning `start_check_skipped`.
- **Behaviour change.** A deploy with a failed migration ends with the code `migration_failed` and names the migration, the statement and PostgreSQL's code, for example `Migration app/000012_orders failed at statement 2: SQLSTATE 42P07 duplicate_table`. It was `command_failed` without a cause. The message of PostgreSQL stays in the server's log, because it can contain stored values.

Additions:

- Console: `Command.AllowCheckStart()` declares a service command, and the leading flag `--check-start` (`cli.CheckStart`) asks it whether it can start: it loads its configuration, builds its application, prints one JSON line and starts nothing. `serve`, `queue:work` and `schedule:work` of the framework's console have it, and `command:list` shows it as `check_start`. See [let a deploy check a service command](docs/guides/developer-tooling-and-testing.md#let-a-deploy-check-a-service-command).
- Migrations: `migrate.RunResult.Failure`, `failure` in the JSON of `migrate up`, holds the statement, the database code and PostgreSQL's code with its name. The error text of an ordinary migration names them too. See [read a failed migration](docs/guides/migrations-and-seeding.md#read-a-failed-migration) for the common codes and what to look for.

Corrected behaviour:

- A standard deploy that is refused with `migration_reconciliation` names the migrations that the release does not contain or has changed, as a feature review does.
- The log of slow statements shows every `sqlstate` that PostgreSQL publishes. It left out most of them, such as a missing table or a syntax error.

## v0.4.2 — 2026-12-23

Corrections of the deploy tools only. The Go packages, generated code and configuration keys are unchanged, and there is no migration. The deploy tools bundle changes, so run `ACTION=tools-plan` and `ACTION=tools-apply` on each server before its next deploy.

What needs a look before the upgrade:

- **Blocked server fix.** On a server with host features, a deploy that failed before its start, for example in a database migration, stopped the application, and then no command could release the instance: only a replacement server could. The same happened to any operation that failed in its first steps, or that a crash, power loss or reboot interrupted. `ACTION=reconcile` releases the instance after a failure in any phase. It starts nothing, runs no migration and restores no backup. Then deploy a corrected release or the same one again, or roll back when the failed release applied no migration. A server that the older tools left blocked is released the same way after `ACTION=tools-apply`. See [recover from a failed or interrupted operation](docs/guides/host-capabilities-troubleshooting.md#recover-from-a-failed-or-interrupted-operation).
- **Behaviour change.** After such a deploy, `restart`, `stop`, `down` and `up` refuse with `release_unfinished` until a deploy or a rollback succeeds, because the database can lack what the release needs. `ACTION=config` stores the setting, starts nothing and ends with that error. `ACTION=status` and `ACTION=reconcile` report `release_unfinished`.
- **Behaviour change.** After a reconciled failed start, `ACTION=config` starts every role that should run. It left them stopped, or refused a change of only a service secret.
- **Behaviour change.** A feature rollback refuses a release whose migrations and seeding never completed on the instance. `previous` in `ACTION=status` is the release that the last successful operation left live, not one that failed after it.
- **Behaviour change.** A release that does not fit the database is refused with `migration_reconciliation` and the names of the migrations that it does not contain or has changed. The refusal was `command_failed` without a cause. `ACTION=migrate-status` returns the reason `reconciliation_required` with the problems of each target, as its guide says; it returned `command_failed`.

Corrected behaviour, on a server with host features:

- `ACTION=status` answers after a deploy that failed while it removed or added a role. `maintenance` is null when the interrupted operation left no usable configuration.
- A first release that brings a service secret can be reconciled when it does not start.
- `ACTION=config`, and a deploy that brings a new service secret, refuse settings whose storage belongs to another instance before they stop anything.
- A process that was killed, or a server that lost power, while it wrote the record of an operation left a temporary file or a record without a result. Every later command refused because of it, or the next deploy failed after it had stopped the application. Neither blocks anything, also when older tools left it.
- After a boot that started nothing, for example because nginx was not ready, a deploy, a rollback or `ACTION=config` starts every role that should run. It took them for roles that you had stopped, and left them stopped. `down`, `up` and a change of one role refuse at once and name what comes first; they waited for the stopped roles and then failed.
- `ACTION=report` answers while a release removes copies or a role, and after it failed.
- `ACTION=reconcile`, `ACTION=status` and `ACTION=logs` work when the local profile already describes the next release.

## v0.4.1 — 2026-12-22

Corrections only, from a check of the whole codebase against its own documentation: every guide, comment, example and skill was compared with the source, and the defects found on the way are fixed. No migration, no exported API change and no new configuration key. Pin, regenerate and rebuild the client as for any release. The deploy tools bundle changes, so run `ACTION=tools-plan` and `ACTION=tools-apply` on each server before its next deploy.

What needs a look before the upgrade:

- **Security fix.** The trusted proxy example in the guide declared `Forwarded` beside `X-Forwarded-For`. Behind a proxy that writes only `X-Forwarded-For`, a client could choose its own IP address through `Forwarded`. If you copied it, declare only the headers your proxy writes. See [trusted proxies](docs/guides/http-trusted-proxy.md).
- **Security fix.** Request capture stored the content of a multipart file part whose file name was empty, in an unreadable encoding, or in a header that cannot be read. Redacted capture keeps only its name, media type and size, and masks a part whose header leaves its kind open.
- **Data-loss fix.** Orphan inspection, pruning and extension cleanup treated an owner hidden by a model's global scope as deleted and could remove its translations, metadata and attachments. Every stored owner row counts as existing.
- **Data-loss fix.** Translations, metadata and attachments written after a table rename under a pinned `StorageModel` became unreadable at the next rename. New rows record the storage model. Rows already written that way still depend on the table keeping its name.
- **Data-loss fix.** A row stream whose context ended before the last row could look complete. `Rows.Err` now returns the context's error.
- **Data-loss fix.** An outbox job or workflow that the Redis queue refused because of its stored state was marked permanently failed on the first attempt. It stays pending and is retried under the publisher's attempt budget.
- **Data-loss fix.** A plain WebSocket handler that was behind on its input lost the messages it had not read when the peer closed. `Read` returns the messages that arrived whole, then `fault.Closed`. A shutdown of the server and an expired session still end input at once.
- **Data-loss fix.** A catch-up schedule with overlap protection skipped an interrupted occurrence while a dead or cancelled run still held its overlap lease. It waits for the lease up to `OverlapTTL`, no longer than `Timeout`, and runs when it is free; an occurrence that is still blocked then is skipped as `overlap_busy`.
- **Behaviour change.** `str.Slug` deleted vowel signs, tone and voicing marks outside Latin and Greek, wrote Cyrillic й, ї and ё as и, і and е, and left Hangul decomposed. It keeps such letters and marks in composed form, so a slug built from such text can differ from a stored one. ASCII, Latin, Greek and Han slugs are unchanged.
- **Behaviour change.** A wrong or rotated OAuth client secret, or another client configuration that the token endpoint refuses, is an operational error (500, reported as a server failure). It was `auth.Unauthenticated` (401). A used or expired code still is.
- **Behaviour change.** `EventLogout` names the owner of the revoked credential, or no subject when that cannot be read. It named the caller of the request, who can be another account. `BrowserSessions.Logout` reports the event too.
- **Behaviour change.** `Dispatcher.Redispatch` and the archive's `Store.Retry` return the new job ID beside an error when the queue may have accepted the job. `failed-jobs retry` prints that ID with `acceptance=unknown`, and `failed-jobs list` shows `retried_at`.
- **Behaviour change.** Failures of different jobs and schedules with the same outer error type were merged into one telemetry issue that named none of them. Each operation has its own issue, whose code reads `name kind error-type`. The merged issues age out under `Retention.Issue`.
- **Behaviour change.** On Unix, `dev` gives its helpers no terminal input. One Enter could stop a helper such as Vite and hang the portal. Keyboard shortcuts of a helper no longer work.
- **Behaviour change.** A release that adds, removes or changes a realtime channel can start under the same realtime namespace once the previous release is stopped. Its hub waits up to twice the connection TTL (60 seconds at the default) for the old channel policy to expire, with one warning in the log. It failed at once with `websocket.PolicyConflict`, which failed the deploy, and still fails when a channel of the previous release keeps history longer than the wait. With `Realtime.Shared` the HTTP server starts after the wait. A new namespace avoids it. See [rolling deploys and cutover](docs/guides/websocket-distributed.md#rolling-deploys-and-cutover).
- **Behaviour change.** A realtime process reports `websocket.PolicyConflict`, not corrupt state, when its channels declare no history and the namespace holds the history layout, and when more connections are stored than its lowered `MaxConnections` allows.
- **Behaviour change.** With a Redis `PoolTimeout` shorter than `OperationTimeout`, a request that finds every pooled connection in use is answered 503 with `Retry-After: 1` and logs no error. It was a logged 500. By default the two are equal and the operation deadline ends the wait first, as before.
- **Behaviour change.** The Redis realtime script has a new digest. Its first load starts a new history epoch, so a client that resumes from a saved position resynchronizes once after the upgrade.

Input that is refused:

- **Input rejection.** An application that declares a queued listener with `features.events.queued_listeners` off is refused at Build, unless one of its providers constructs an `events.ListenerQueue` for the bus. It started and then failed every dispatch of that topic. Enable the setting or listen synchronously.
- **Input rejection.** Auditing a model with a custom-codec column that declares no parameter type is refused at construction, naming the column. It rolled back every audited write that captured the column: a create, a delete, or an update that assigned or changed it. Declare it with `codec.WithParameterType`.
- **Input rejection.** `features.maintenance.defaults.disabled = true` is refused at Build while `features.maintenance` is enabled; it turned nothing off. Set `disabled` on a task, or `features.maintenance.enabled` to `false`.
- **Input rejection.** `down`, `up` and `maintenance:status` fail with a memory maintenance store. They reported success while the serving processes were never paused. Configure a shared `maintenance.store`.
- **Input rejection.** Typed JSON checks the elements of a `value.List` like those of a slice: unknown, missing, wrong-case and null members are refused. Stored documents of a type that holds a `value.List` can stop loading if their list elements lack a required field that was added later or keep a removed one. This covers JSON model columns, typed Redis values, queued payloads, events and audit records. Rewrite such documents, or make the added field `value.Optional`.
- **Input rejection.** A Redis user other than `default` needs a password; the driver connected without authenticating. A Redis host with a port or brackets is refused; use the `port` setting. A bare IPv6 address is accepted.
- **Input rejection.** The outbox refuses a job or workflow scheduled more than `jobs.MaxDelay` (365 days) ahead on a durable backend, so the business transaction fails. Publication failed permanently later.
- **Input rejection.** A NUL character, an unpaired backslash at the end of a `like` value, and an unsigned value above `math.MaxInt64` in a datatable filter on an integer column are answered with 400. They were a 500.
- **Input rejection.** A semaphore refuses an empty encoded key, with which every caller without an identifier shared one resource. `Leases.Export` is refused on a backend without `lease.TransferBackend`, where the token could not be restored.
- **Input rejection.** `config.DecodeObject` refuses a nil value for a built-in string or secret setting, which became the text `null`. `validation.ULID` refuses shorter strings that contain U+017F.
- **Input rejection.** A server-sent event's `Retry` between zero and one millisecond is refused. It was written as `retry: 0`, which tells the client to reconnect at once.
- **Input rejection.** Generation refuses `//anvil:ignore` followed by other text on an enum constant, a `client:"max=..."` option on a setting that is not a plain string, and a `client:"env=..."` name that is not a JavaScript identifier.
- **Input rejection.** A frontend catalog key with `$plural` forms in one locale needs them in every locale that defines it. The export names the locale, file and key.
- **Input rejection.** `anvil make` run by a tool of another framework release is refused before it writes anything.
- **Input rejection.** `Disk.PutFile` refuses a FIFO or another special file at once. A FIFO without a writer blocked the call.
- **Input rejection.** Test kit: a second `RunHTTP` or `RunHTTPS` for an application that already serves or has served HTTP fails the test at that call. The event fake fails every assertion after `MaxEvents` dispatches instead of answering from an incomplete record.

Corrected behaviour:

- Database: an ambient `PGSSLCERTMODE` no longer withholds the configured client certificate. A negative sticky read window has its own message. Rolling back over a migration that `migrate up` can finish says so.
- ORM: `DetachMany`, `UpdatePivot`, `SyncWithoutDetaching` and `Toggle` succeed on a source with more links than the relation write limit when the links of the passed targets fit it. An update that assigns an encrypted pivot field works without hooks. `rows.InsertFrom(...).Values` stores native enum values and custom codecs without a parameter type.
- Model check: `anvil models check` handles renamed columns and tables, changed column types, enums of the framework, plugins and other modules, prerequisites in the order the registry runs them, constraints after a `NOT ENFORCED` one, and `char(n)` columns whose trailing spaces change a comparison.
- Lint: `anvil lint --no-raw` checks directories that hold only test files, and external tests that import their package both directly and through a helper.
- Extensions: text stored before a translated field's `MaxBytes` was lowered stays readable; the limit applies to writes.
- Attachments: a stored file whose name is empty, too long or holds control characters attaches to an email under a cleaned or shortened name. After `Policy.MaxFiles` was lowered, an owner with more files can be listed and loaded; only further appends are refused.
- Storage: a listing with a prefix without a final slash returns the child prefix. A partly failed `DeleteMany` reports an unknown outcome. Objects over a lowered size limit can be deleted, and a listing counts them as skipped. A conditional copy streams with the source's size. A copy within one S3 bucket reports an oversized source as `LimitExceeded`. An SVG that starts with a comment is detected as SVG.
- Jobs: `jobs.ThrottleExceptions` counts an attempt that ended at its `Policy.Timeout`. `Publisher.Failed` accepts a selection without a limit and lists up to 100 rows. The startup warning about a queue that this process does not consume covers the queue of queued listeners.
- Scheduler: a date whose midnight is skipped by daylight saving, and zones that change by half an hour, are visited correctly; a job restricted to Saturday no longer runs on Sunday. An occurrence that waited for a free slot when maintenance began is recorded as missed when it is older than `Grace`. A cancelled manual run is recorded as stopped, and a lost overlap lease as `overlap_lost`.
- Cache: `Pull` always reads the store. Invalidating a file cache removes every entry of the namespace or returns an error. Processes that start a file cache on the same empty root at the same time all start. A refresh that finds another instance filling the key is no longer logged as failed.
- Leases: an acquisition cut off by `Manager.Close` returns `fault.Closed`, which still matches `context.Canceled`. Of a concurrent `Export` and `Release`, one wins.
- Redis: `pubsub` supervision ends at once when the key codec fails or the broker closes. A received message over the payload limit ends its subscription before it is copied. A realtime revision advances when expired presence is removed, so the member is reported as left at the next refresh.
- WebSocket: a new local subscription receives events in publication order. A failing `Left` hook no longer leaves the generated client subscribed. A frame sent while the server drains a connection no longer aborts the drain. A full byte budget disconnects the connections that hold it.
- HTTP: a path below a file, or a name too long for the filesystem, is a 404. Local downloads and directory assets use sendfile again, and a response that leaves the request body unread half-closes the connection. A paginated endpoint delivers the page its handler returned when the deadline has just expired. The 412 and 416 answers of a download are localized. An event stream whose connection fails ends normally instead of being logged as a failed response.
- Webhooks: a delivery without a declared length that exceeds the limit is answered 413. Recording an attempt that failed before sending is bounded to 10 seconds.
- HTTP client: `Do`, `Stream` and `Download` return the response of a server that answered before it read the whole upload. `Download` reports a long non-2xx response as `status_failed` and retries retryable statuses. A `Stream` callback that fails with another call's status error is captured as `consumer_failed`.
- Authentication: issuing a session or token and changing an MFA factor succeed when the context ends during or just after COMMIT; they returned an error although the change was committed. `BrowserSessions` still returns the context's error and sets no cookie. A password reset or an email verification whose after-commit work fails returns the changed model beside that error and still sends its event, and the reset still clears its lockout. `IssueTicket` succeeds while a refresh of the same token family commits. `mfa.ProvisioningURI` encodes spaces as `%20`.
- Validation and values: `str.Singular` returns cache, headache, menu, emoji and API for their plurals. Concurrent `countries.SetDefault` calls wait for each other. The depth and node limits of typed JSON count JSON levels only, not pointers or `value` wrappers.
- Contracts: a manifest with a large example or a long `OneOf` list can be read and projected. Every client surface entry of an application with public configuration declares `PublicEnv` and `decodePublicEnv`. A multipart part named `body` keeps its own file limits.
- Generator: a DTO can use the generated `<Union>Kind` and message `<Name>Key` types of its own package. An interrupted plugin publication recovers after a dropped file was already deleted. `make migration --create` quotes the table name. The owner example of a model scaffold compiles.
- TypeScript client: a tab that loads while another tab renews the session waits for the new token. An origin-relative signed link works with a path in `baseURL`. List rows use the new labels after a locale switch. A null list passes `Distinct`, as on the server.
- Datatable: an import keeps the reader's error, and returns its report when a callback panics.
- Images: a still GIF keeps transparency and exact colors. `Frames(imaging.FirstFrame)` works with `ToSRGB()` and preserved metadata, except for AVIF sequences. An invalid EXIF orientation reads as normal, and stray bytes before a JPEG marker are skipped. A JPEG converted to PNG or ICO has 8 bits per channel. An ICO decodes its deepest entry. A word that fits is no longer wrapped because of the space after it.
- Telemetry and logging: latency and HTTP-error rules judge the last minute while the current one has too few requests. A 404 from a declared route is no longer a security issue, and only a real `.env` path matches that probe. Log times use the local zone when it is configured. A full request log context can be decoded.
- Application: statement logging and the application clock also apply to `migrate` and `seed` run through `App.RunDatabaseCommand`. A configured realtime publisher logs through the application logger. A managed task that fails during boot is reported as the failure, once. A provider that gives up on its own deadline is named. Telemetry together with `application.WithObservability` is refused with an error that names telemetry.
- Console: Ctrl-C ends a password prompt. `--during-maintenance` accepts configuration flags with `jobs`, `down`, `up` and `maintenance:status`. A large maintenance state can be read back.
- Development server: a `Watched` glob that starts with `./` or `../` matches, a directory named there is watched even when it is hidden or a symlink, and the last line of a process without a newline is shown.
- Test kit: closing a closed WebSocket client returns nil. `pgapp.Bind` keeps the application's connection policy. `plain.DialURL` returns a redirect instead of following it. `factory.Faker.TimeBetween` stays in its range.
- Tools: `anvil deploy`, `docs` and `doctor` find a module cache saved with `go env -w`. `docs check` reads a skill in a folder named like a build directory.

Deploy tools:

- `ACTION=config` accepts a setting that only a newer uploaded release declares, so a release that requires a new setting can be deployed without a second release. See [configuration](docs/guides/deployment-releases.md#release-lifecycle-and-configuration).
- Standard instances: a recovered release can be rolled back to. Deploying the current or a retained archive again after a profile edit works. An interrupted source-map copy is completed on retry. A runtime setting with a Unicode line separator no longer leaves the instance stopped.
- Feature instances: one earlier automatic restart of a service, at any time since its start, no longer fails every named restart, stop, `down`, `up`, configuration change or release that keeps that service running.
- Feature instances: after a failed restart of one role or copy, every later operation refused, with no action that released the instance. `ACTION=reconcile` now does and leaves the other services alone, also when one of them restarted or stopped meanwhile or when cleanup could not prove that everything was closed. A failure message names that step when it applies, and says so when it does not: a failure before the start, such as a failed migration, still cannot be released.
- Feature instances: `down` and `up` refuse with `admission_pending` before they change the shared pause when the last release or restart did not complete. The pause changed, and then the action failed.
- Feature instances: the first backup and a deferred certificate check run after the release is recorded, so an interruption of either no longer stops the public release. A setting sent before the first release is refused with `no_release` and the way forward.
- Feature instances: a deploy or rollback starts a failed or crash-looping enabled service and leaves a service that an operator stopped alone. After `up`, a copy that was not running before `down` stays stopped, and `status` restarts nothing. A cleaned failure can be reviewed. Deploying the current release again keeps `previous`. Operating one copy while a sibling restarts is refused before any change. More than 16 service secrets are accepted.
- Network and certificates: a deploy that failed after the managed DNS step can be reconciled. A host name of a release that was only reviewed is not added to the public opening. Firewall rules are compared without regard to order. A failed first certificate can be issued again, the renewal check covers every open copy, and a feature deploy retries a deferred check.
- Hosts: a pending package install resumes after a reboot. An interrupted tool upgrade or first install resumes with the same command, and an upgrade refuses a tool bundle that lacks any of its files. A restore works when `max_connections` changed around the base backup.
- Hosts: a certificate renewal that was running when a package installation began, or a backup that was waiting for an interrupted one, left that installation unfinished: every retry was refused with `package_service_changed`. The start and the end of such a scheduled run are ignored there and between the review and the confirmation of a release. A failed run still refuses.
- Rehearsals: the clock no longer renews the test certificate during a rehearsal that crosses 00:00 or 12:00 UTC. A renewal between a plan and its confirmation made the rehearsal fail.
- Client: a release build includes a prebuilt executable under `deploy/bin/`. Following logs or an open server shell no longer blocks other commands of the same checkout.

Documentation:

- Every guide, README, package comment, field comment, compatibility rule, example and skill was checked against the source, and the statements that no longer held are corrected.
- Every exported constant and variable, and every field an application sets, has a comment that says what it is for, so `go doc` and an editor hover answer for all of them. 3,536 had none; no declaration is staged without a comment any more.
- The `Table` field of a generated model table has its own comment. Regenerate with this release; `anvil generate --check` reports the older output as changed.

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
