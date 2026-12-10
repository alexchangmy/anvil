// Package officequeries exercises relationships through an intermediate model,
// one-of-many relationships, ad-hoc relation aggregates and a global scope
// declared with a relation-existence predicate.
package officequeries

import (
	"time"

	"github.com/alexchangmy/anvil/database/relation"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/value"
)

//anvil:model table=office_regions var=Regions key=ID identity=false
type Region struct {
	ID model.ID[Region] `anvil:"member=ID"`
	// Code is the key shared by every polymorphic target type.
	Code       string
	Name       string
	Employees  relation.Many[Employee]
	Notes      relation.Many[Note]
	LatestHire relation.One[Employee]
}

//anvil:model table=office_offices var=Offices key=ID identity=false
type Office struct {
	ID         model.ID[Office] `anvil:"member=ID"`
	Code       string
	RegionID   model.ID[Region]
	Name       string
	DeletedAt  value.Nullable[time.Time] `anvil:"role=soft-delete"`
	Newest     relation.One[Employee]
	Earliest   relation.One[Employee]
	TopEarner  relation.One[Employee]
	Region     relation.One[Region]
	Headcount  relation.Value[int64]
	Colleagues relation.Many[Employee]
	Notes      relation.Many[Note]
	Labels     relation.Through[Label, Labeling]
	Desks      relation.Many[Desk]
}

//anvil:model table=office_employees var=Employees key=ID identity=false
type Employee struct {
	ID       model.ID[Employee] `anvil:"member=ID"`
	OfficeID model.ID[Office]
	Name     string
	Salary   int64
	HiredAt  time.Time
	Region   relation.One[Region]
}

// doc-example:begin model-relations-5
// MorphName declares the stored discriminator of regions in polymorphic relationships.
func (Region) MorphName() model.MorphName { return "region" }

// MorphName declares the stored discriminator of offices in polymorphic relationships.
func (Office) MorphName() model.MorphName { return "office" }

// Note belongs to either a region or an office.
//
//anvil:model table=office_notes var=Notes key=ID identity=false
type Note struct {
	ID          model.ID[Note]  `anvil:"member=ID"`
	SubjectType model.MorphName `anvil:"role=column"`
	SubjectID   string
	Body        string
	Region      relation.One[Region]
	Office      relation.One[Office]
}

// doc-example:end model-relations-5

//anvil:model table=office_labels var=Labels key=ID identity=false
type Label struct {
	ID      model.ID[Label] `anvil:"member=ID"`
	Name    string
	Offices relation.Through[Office, Labeling]
}

//anvil:model table=office_labelings var=Labelings key=ID identity=false
type Labeling struct {
	ID            model.ID[Labeling] `anvil:"member=ID"`
	LabelID       model.ID[Label]
	LabelableType model.MorphName `anvil:"role=column"`
	LabelableID   string
}

// Desk is visible only while its office is: its global scope is a relation
// existence predicate over the model's own relation.
//
//anvil:model table=office_desks var=Desks key=ID scopes=anvilDeskScopes identity=false
type Desk struct {
	ID       model.ID[Desk] `anvil:"member=ID"`
	OfficeID model.ID[Office]
	Label    string
	Office   relation.One[Office]
}
