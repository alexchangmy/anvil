package invalid

import "github.com/alexchangmy/anvil/imaging"

func invalid(format imaging.Format) {
	config := imaging.DefaultConfig()
	config.Backend = format
}
