package teamworkflow

import (
	"anvil.test/consumer/genericdto"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/value"
)

//anvil:path pattern=/teams/{team}/projects/{project}
type ProjectPath struct {
	Team    int64
	Project Slug
}

//anvil:path pattern=/teams/{team}/projects/{project}/submissions
type SubmissionPath struct {
	Team    int64
	Project Slug
}

//anvil:dto http=body
type Patch struct {
	Title  value.Optional[value.Nullable[string]] `json:"title,omitzero"`
	Budget value.Optional[int64]                  `json:"budget,omitzero"`
}

//anvil:dto
type ProjectView struct {
	ID     model.ID[Project]      `json:"id"`
	Slug   Slug                   `json:"slug"`
	Title  value.Nullable[string] `json:"title"`
	Budget int64                  `json:"budget"`
}

//anvil:dto http=body
type SubmissionInput struct {
	Name   string `json:"name"`
	Reject bool   `json:"reject,omitempty"`
}

//anvil:dto
type SubmissionView struct {
	ID        model.ID[Submission] `json:"id"`
	ProjectID model.ID[Project]    `json:"project_id"`
	Name      string               `json:"name"`
}

//anvil:union name=Action discriminator=kind
type ActionVariants struct {
	Updated ProjectView    `union:"updated"`
	Queued  SubmissionView `union:"queued"`
}
type ActionEnvelope = genericdto.Envelope[Action]
type ProjectEnvelope = genericdto.Envelope[ProjectView]

// Public catalogue deliberately exposes only the project's opted-in slug.
//
//anvil:dto
type CatalogueItem struct {
	Slug Slug `json:"slug"`
}

//anvil:query
type CatalogueFilters struct {
	Team value.Optional[int64] `query:"team"`
}
