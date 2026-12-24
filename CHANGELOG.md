# Changelog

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
