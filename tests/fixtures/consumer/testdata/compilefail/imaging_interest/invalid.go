package invalid

import "github.com/alexchangmy/anvil/imaging"

func invalid(position imaging.Position) {
	_ = imaging.NewPlan().SmartFill(64, 64, true, position)
}
