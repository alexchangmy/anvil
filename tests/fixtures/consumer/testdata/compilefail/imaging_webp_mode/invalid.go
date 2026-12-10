package invalid

import "github.com/alexchangmy/anvil/imaging"

func invalid(mode imaging.Frames) {
	_ = imaging.NewPlan().Format(imaging.WebP).WebPMode(mode)
}
