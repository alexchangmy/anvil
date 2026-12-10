package invalid

import "github.com/alexchangmy/anvil/imaging"

func invalid(filter imaging.Resampling) {
	_ = imaging.NewPlan().Format(imaging.PNG).PNGCompression(filter)
}
