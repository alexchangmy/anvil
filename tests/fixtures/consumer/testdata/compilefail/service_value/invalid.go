package invalid

import "github.com/alexchangmy/anvil/foundation"

func register(r *foundation.Registrar) error {
	return foundation.Provide(r, foundation.NewKey[int]("count"), "wrong")
}
