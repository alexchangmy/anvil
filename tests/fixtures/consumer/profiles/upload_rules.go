package profiles

import (
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/imaging"
	"github.com/alexchangmy/anvil/validation"
	imagingvalidation "github.com/alexchangmy/anvil/validation/imaging"
)

// doc-example:begin document-kinds
func DocumentRule() validation.Rule[anvilhttp.UploadedFile] {
	return validation.Bail(
		validation.FileMinSize[anvilhttp.UploadedFile](1),
		validation.FileKinds[anvilhttp.UploadedFile](validation.PDFKind(), validation.TextKind(), validation.ZIPContainerKind("docx")),
		validation.FileMaxSize[anvilhttp.UploadedFile](5<<20),
	)
}

// doc-example:end document-kinds

// doc-example:begin image-kinds
func ImageRule(engine *imaging.Engine) validation.Rule[anvilhttp.UploadedFile] {
	jpeg := imagingvalidation.JPEGKind()
	jpeg.Extension = "jpeg"
	return validation.Bail(
		validation.FileMinSize[anvilhttp.UploadedFile](1),
		validation.FileMaxSize[anvilhttp.UploadedFile](5<<20),
		imagingvalidation.KindsWithEngine[anvilhttp.UploadedFile](engine,
			validation.DimensionConstraints{MaxWidth: 10000, MaxHeight: 10000},
			imagingvalidation.JPEGKind(), jpeg, imagingvalidation.PNGKind(),
			imagingvalidation.WebPKind(), imagingvalidation.GIFKind(), imagingvalidation.AVIFKind()),
	)
}

// doc-example:end image-kinds

// doc-example:begin image-inspection-messages
func ImageRuleWithMessages(engine *imaging.Engine) validation.Rule[anvilhttp.UploadedFile] {
	checked := validation.WithImageInspection[anvilhttp.UploadedFile](
		imagingvalidation.NewEngineMeasurer[anvilhttp.UploadedFile](engine),
		func(image validation.ImageRules[anvilhttp.UploadedFile, imaging.Format]) validation.Rule[anvilhttp.UploadedFile] {
			matches := validation.WithMessage(image.Kinds(imagingvalidation.PNGKind()), "Must be a PNG image.")
			dimensions := validation.WithMessage(image.Dimensions(validation.DimensionConstraints{MaxWidth: 10000, MaxHeight: 10000}), "Image dimensions are too large.")
			return validation.Bail(matches, dimensions)
		},
	)
	return validation.Bail(validation.FileMinSize[anvilhttp.UploadedFile](1), validation.FileMaxSize[anvilhttp.UploadedFile](5<<20), checked)
}

// doc-example:end image-inspection-messages
