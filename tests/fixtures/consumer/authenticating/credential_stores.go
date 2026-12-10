package authenticating

import (
	"anvil.test/consumer/passwords"
	"github.com/alexchangmy/anvil/application"
	"github.com/alexchangmy/anvil/auth"
	"github.com/alexchangmy/anvil/auth/lockout"
	"github.com/alexchangmy/anvil/foundation"
	"github.com/alexchangmy/anvil/infrastructure"
	"github.com/alexchangmy/anvil/keyspace"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/ratelimit"
	"github.com/alexchangmy/anvil/redis"
)

// doc-example:begin credential-stores
var CredentialLimitsKey = foundation.NewKey[*ratelimit.Store]("credentials.limits")
var CredentialProtectionKey = foundation.NewKey[*lockout.Store]("credentials.protection")

func CredentialStores(connection redis.ConnectionName) application.Option {
	return application.WithRedisStores(
		infrastructure.RedisRateLimitStore(CredentialLimitsKey, connection, ratelimit.DefaultConfig(keyspace.Namespace{})),
		infrastructure.RedisLockoutStore(CredentialProtectionKey, connection, lockout.DefaultConfig(keyspace.Namespace{})),
	)
}

// doc-example:end credential-stores

// doc-example:begin credential-store-inventory
func CredentialStoreInventory(settings application.Settings, connection redis.ConnectionName) ([]infrastructure.RedisConnectionInventory, error) {
	return application.New(settings, CredentialStores(connection)).RedisKeys()
}

// doc-example:end credential-store-inventory

// PasswordAccount is the application model used by the password provider.
type PasswordAccount = passwords.Account

// doc-example:begin password-lockout
var PasswordAttempts = lockout.DefineLogin("password.accounts", keyspace.StringKeys[string](), lockout.DefaultLimits())

func ProtectPasswordLogin(resolver foundation.Resolver, protectionKey foundation.Key[*lockout.Store], login *auth.PasswordLogin[PasswordAccount, model.ID[PasswordAccount], string]) (*auth.PasswordLogin[PasswordAccount, model.ID[PasswordAccount], string], error) {
	store, err := foundation.Resolve(resolver, protectionKey)
	if err != nil {
		return nil, err
	}
	throttle, err := PasswordAttempts.Bind(store)
	if err != nil {
		return nil, err
	}
	return login.WithLockout(throttle)
}

// doc-example:end password-lockout
