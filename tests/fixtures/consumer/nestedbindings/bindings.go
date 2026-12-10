package nestedbindings

import (
	"context"
	"github.com/alexchangmy/anvil/database"
	"github.com/alexchangmy/anvil/database/orm"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/http/modelbinding"
	"github.com/alexchangmy/anvil/model"
)

// doc-example:begin scoped-model-binding-path

//anvil:path pattern=/teams/{team}/projects/{project}/tasks/{task}
type Path struct {
	Team    model.ID[Team]
	Project Slug
	Task    Slug
}

// doc-example:end scoped-model-binding-path

//anvil:dto http=response
type Reply struct {
	Team    string `json:"team"`
	Project Slug   `json:"project"`
	Task    Slug   `json:"task"`
}

// doc-example:begin scoped-model-binding-types
type TeamProject = modelbinding.Models[Team, Project]
type Resources = modelbinding.Models[TeamProject, Task]

// doc-example:end scoped-model-binding-types
type Request = modelbinding.Input[Path, anvilhttp.NoQuery, anvilhttp.NoBody, Resources]
type TransportRequest = anvilhttp.Input[Path, anvilhttp.NoQuery, anvilhttp.NoBody]

func Transport(access anvilhttp.Access) anvilhttp.Endpoint[Path, anvilhttp.NoQuery, anvilhttp.NoBody, Reply] {
	nestedShowRoute := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "nested.show", Method: anvilhttp.GET, Access: access}, PathDescriptor())

	return anvilhttp.DefineEndpoint(nestedShowRoute, anvilhttp.EmptyQuery(), anvilhttp.EmptyBody(), ReplyResponse(200))
}
func ProjectBySlug(db database.Executor) modelbinding.Resolver[Path, Project] {
	return modelbinding.ByColumn(db, ProjectRecords.Query().Where(orm.Eq(ProjectRecords.Enabled, true)), ProjectRecords.Slug, func(path Path) Slug { return path.Project })
}

// doc-example:begin scoped-model-binding-projects
func Projects(db database.Executor) modelbinding.Resolver[Path, TeamProject] {
	teams := modelbinding.ByKey(db, orm.Keyed(TeamRecords.Query(), TeamRecords.Key()), func(path Path) model.ID[Team] { return path.Team })
	return modelbinding.ThroughRelation(db, teams, TeamLinks.Projects.Where(orm.Eq(ProjectRecords.Enabled, true)), ProjectRecords.Slug, func(path Path) Slug { return path.Project })
}

// doc-example:end scoped-model-binding-projects
// doc-example:begin scoped-model-binding-resolve
func Resolve(db database.Executor) modelbinding.Resolver[Path, Resources] {
	teamsEndpoint := Projects(db)

	return modelbinding.ThroughSelectedRelation(db, teamsEndpoint, func(previous TeamProject) Project { return previous.Child }, ProjectLinks.Tasks, TaskRecords.Slug, func(path Path) Slug { return path.Task })
}

// doc-example:end scoped-model-binding-resolve
func Handle(_ context.Context, input Request) (Reply, error) {
	return Reply{Team: input.Model.Parent.Parent.Name, Project: input.Model.Parent.Child.Slug, Task: input.Model.Child.Slug}, nil
}
