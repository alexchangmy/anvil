package validationrules

import (
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/imaging"
	"github.com/alexchangmy/anvil/validation"
	imagingvalidation "github.com/alexchangmy/anvil/validation/imaging"
)

func avatarUploadRules() validation.Rule[anvilhttp.UploadedFile] {
	// doc-example:begin avatar-upload-rules
	avatar := validation.Bail(
		validation.FileMaxSize[anvilhttp.UploadedFile](5<<20),
		validation.FileContentTypes[anvilhttp.UploadedFile]("image/png", "image/jpeg"),
		imagingvalidation.Dimensions[anvilhttp.UploadedFile](imaging.DefaultLimits(),
			validation.DimensionConstraints{MinWidth: 128, MaxWidth: 4096, RatioWidth: 1, RatioHeight: 1}),
	)
	// doc-example:end avatar-upload-rules
	return avatar
}

func engineUploadDimensions(engine *imaging.Engine) validation.Rule[anvilhttp.UploadedFile] {
	// doc-example:begin engine-upload-dimensions
	dimensions := imagingvalidation.DimensionsWithEngine[anvilhttp.UploadedFile](engine,
		validation.DimensionConstraints{MaxWidth: 4096, MaxHeight: 4096})
	// doc-example:end engine-upload-dimensions
	return dimensions
}
