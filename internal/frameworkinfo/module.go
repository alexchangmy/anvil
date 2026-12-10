// Package frameworkinfo owns the framework module identity used by development
// tooling. Go requirements remain owned by the selected module's go.mod.
package frameworkinfo

const ModulePath = "github.com/alexchangmy/anvil"
const GenerationManifest = ".anvil-gen.json"

// GenerationGuard is the persistent advisory-lock inode retained by generation.
const GenerationGuard = ".anvil-generate.guard"
const DeployEntry = "tools/deploy/local/cli.py"
