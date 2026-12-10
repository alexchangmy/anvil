package security

import (
	"github.com/alexchangmy/anvil/clock"
	"github.com/alexchangmy/anvil/secret"
	"github.com/alexchangmy/anvil/webhook"
)

// doc-example:begin repository-account-type
// RepositoryAccountID identifies the configured repository owner.
type RepositoryAccountID int64

// doc-example:end repository-account-type

func repositoryVerifier(githubSecret secret.String, account RepositoryAccountID) (*webhook.Verifier[RepositoryAccountID], error) {
	// doc-example:begin webhooks-2
	config := webhook.GitHubConfig("github") // or ShopifyConfig / SlackConfig
	return webhook.New(config, account,
		[]secret.String{githubSecret}, clock.System{})
	// doc-example:end webhooks-2
}
