module anvil.test/plugindep

go 1.27.1

require (
	anvil.test/pluginbase v0.0.0
	github.com/alexchangmy/anvil v0.0.0
)

require (
	github.com/Masterminds/semver/v3 v3.5.0 // indirect
	github.com/andybalholm/brotli v1.3.0 // indirect
	github.com/coder/websocket v1.8.16 // indirect
	golang.org/x/crypto v0.59.0 // indirect
	golang.org/x/net v0.63.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
	golang.org/x/text v0.44.0 // indirect
)

replace anvil.test/pluginbase => ../plugin_base

replace github.com/alexchangmy/anvil => ../../..
