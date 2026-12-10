package invalid

import (
	h "github.com/alexchangmy/anvil/http"
)

type First struct{ File h.UploadedFile }
type Second struct{ File h.UploadedFile }

var _ = h.DefineMultipart[First](h.FilePart("file", func(input *Second) *h.UploadedFile { return &input.File }))
