// Package pivothooks exercises many-to-many synchronization through a pivot
// model with local lifecycle hooks and a registered provider observer.
package pivothooks

import (
	"github.com/alexchangmy/anvil/database/relation"
	"github.com/alexchangmy/anvil/model"
)

//anvil:model table=hook_projects var=Projects key=ID identity=false
type Project struct {
	ID      model.ID[Project] `anvil:"member=ID"`
	Name    string
	Members relation.Through[Person, Assignment]
}

//anvil:model table=hook_people var=People key=ID identity=false
type Person struct {
	ID   model.ID[Person] `anvil:"member=ID"`
	Name string
}

// Assignment is the pivot; every normal write runs its hooks and observers.
//
//anvil:model table=hook_assignments var=Assignments key=ID hooks=anvilAssignmentHooks identity=false
type Assignment struct {
	ID        model.ID[Assignment] `anvil:"member=ID"`
	ProjectID model.ID[Project]
	PersonID  model.ID[Person]
	Role      string
}
