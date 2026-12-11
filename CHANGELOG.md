# Changelog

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
