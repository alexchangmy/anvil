// Package enumlists declares enum columns whose database constraints list their cases.
package enumlists

import (
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/value"
)

// doc-example:begin enum-list-declarations

//anvil:enum
type Status string

const (
	Draft     Status = "draft"
	Published Status = "published"
	Archived  Status = "archived"
)

//anvil:enum
type Role string

const (
	Reader Role = "reader"
	Editor Role = "editor"
)

//anvil:model table=enum_list_documents var=Documents key=ID
type Document struct {
	ID    model.ID[Document]
	Title string
	// Status holds every Status case; its constraint lists them all.
	Status Status
	// Roles holds a JSON array of Role cases; its constraint lists them all.
	Roles value.JSON[[]Role] `anvil:"default=database"`
	// Stage is a deliberately narrower column: it never holds Archived.
	Stage Status `anvil:"values=Draft|Published"`
}

// doc-example:end enum-list-declarations
