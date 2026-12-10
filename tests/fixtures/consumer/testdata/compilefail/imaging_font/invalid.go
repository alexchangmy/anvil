package invalid

import "github.com/alexchangmy/anvil/imaging"

func invalid(bytes []byte) {
	_ = imaging.TextOptions{Font: bytes}
}
