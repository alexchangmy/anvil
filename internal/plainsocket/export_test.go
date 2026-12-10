package plainsocket

import "github.com/alexchangmy/anvil/websocket/plain"

// Ownership inspects the serving instance used by the public test connection.
func Ownership[In, Out any](c plain.Conn[In, Out]) (owners, bytes int) {
	p := c.(*connection[In, Out]).peer
	p.listener.mu.Lock()
	defer p.listener.mu.Unlock()
	return p.total.Active(), p.listener.bytes
}
