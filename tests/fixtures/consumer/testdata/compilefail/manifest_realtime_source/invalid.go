package invalid

import (
	"github.com/alexchangmy/anvil/contract/manifest"
	"github.com/alexchangmy/anvil/websocket"
)

var invalid = manifest.Sources{Realtime: &websocket.Config{}}
