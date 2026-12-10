package invalid

import "github.com/alexchangmy/anvil/imaging"

func invalid(blend imaging.BlendMode) {
	_ = imaging.NewPlan().FillAt(100, 100, true, blend)
}
