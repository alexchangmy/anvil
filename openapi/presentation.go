package openapi

import "github.com/alexchangmy/anvil/contract"

func presentationSchema(schema object, hint contract.Presentation) object {
	if hint != (contract.Presentation{}) {
		schema["x-anvil-presentation"] = hint
	}
	if hint.Kind == contract.PasswordPresentation {
		schema["writeOnly"] = true
	}
	return schema
}
