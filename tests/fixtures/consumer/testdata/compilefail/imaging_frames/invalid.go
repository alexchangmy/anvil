package invalid

import "github.com/alexchangmy/anvil/imaging"

func invalid(position imaging.Position) {
	_ = imaging.NewPlan().Frames(position)
}
