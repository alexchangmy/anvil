// Package nestedbindings exercises alternate keys and nested route resources.
package nestedbindings

import (
	"context"
	"errors"
	"github.com/alexchangmy/anvil/database/relation"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/value"
	"time"
)

type Slug string

//anvil:model table=teams var=TeamRecords key=ID identity=false
type Team struct {
	ID       model.ID[Team]
	Name     string
	Projects relation.Many[Project]
}

//anvil:model table=projects var=ProjectRecords key=ID identity=false retrieval=projectRetrievalHooks
type Project struct {
	ID        model.ID[Project]
	TeamID    model.ID[Team] `anvil:"role=column"`
	Slug      Slug
	Enabled   bool                      `anvil:"role=column"`
	DeletedAt value.Nullable[time.Time] `anvil:"role=soft-delete"`
	Team      relation.One[Team]
	Tasks     relation.Many[Task]
}

//anvil:model table=tasks var=TaskRecords key=ID identity=false
type Task struct {
	ID        model.ID[Task]
	ProjectID model.ID[Project] `anvil:"role=column"`
	Slug      Slug
}

type Trace struct {
	Projects int
	Fail     bool
}
type traceKey struct{}

func WithTrace(ctx context.Context, trace *Trace) context.Context {
	return context.WithValue(ctx, traceKey{}, trace)
}

var RetrievalFailure = errors.New("test project retrieval failed")
