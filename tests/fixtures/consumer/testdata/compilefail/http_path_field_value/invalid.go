package invalid

import anvilhttp "github.com/alexchangmy/anvil/http"

type UserPath struct{ ID int }

var invalid = anvilhttp.Param[UserPath, string]("user", anvilhttp.StringPath[string](), func(path *UserPath) *int { return &path.ID })
