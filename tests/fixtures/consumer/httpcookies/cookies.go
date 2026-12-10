// Package httpcookies demonstrates typed preference cookies over native HTTP.
// These are client preferences, not authenticated identity or authorization.
package httpcookies

import (
	"encoding/json"
	stdhttp "net/http"
	"time"

	"anvil.test/consumer/httpkernel"
	"anvil.test/consumer/models"
	"github.com/alexchangmy/anvil/clock"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/value"
)

type Locale string

func options() anvilhttp.CookieOptions {
	result := anvilhttp.DefaultCookieOptions()
	result.MaxAge = time.Hour
	return result
}

var SelectedUser = anvilhttp.DefineCookie("__Host-selected-user", anvilhttp.ModelIDCookie[models.User](), options())
var Language = anvilhttp.DefineCookie("locale", anvilhttp.StringCookie[Locale](), options())
var State = anvilhttp.DefineCookie("state", anvilhttp.TextCookie[models.Status, *models.Status](), options())
var Select = anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "preferences.select", Method: anvilhttp.POST, Access: anvilhttp.Public}, httpkernel.UserPathDescriptor())
var Read = anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "preferences.read", Method: anvilhttp.GET, Access: anvilhttp.Public}, anvilhttp.StaticPath("/preferences"))
var Clear = anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "preferences.clear", Method: anvilhttp.DELETE, Access: anvilhttp.Public}, anvilhttp.StaticPath("/preferences"))

type Preferences struct {
	User   value.Optional[model.ID[models.User]] `json:"user,omitzero"`
	Locale value.Optional[Locale]                `json:"locale,omitzero"`
	State  value.Optional[models.Status]         `json:"state,omitzero"`
}

func Handler(keys anvilhttp.SigningKeys, applicationClock clock.Clock) (stdhttp.Handler, error) {
	signer, err := anvilhttp.NewCookieSigner(keys, applicationClock)
	if err != nil {
		return nil, err
	}
	selected := SelectedUser.Signed(signer)
	if err := selected.Validate(); err != nil {
		return nil, err
	}
	return anvilhttp.NewRouter(anvilhttp.HandleRaw(Select, func(w stdhttp.ResponseWriter, r *stdhttp.Request, path httpkernel.UserPath) {
		if err := selected.Set(r.Context(), w, path.User); err != nil {
			_ = anvilhttp.WriteError(w, r, err)
			return
		}
		if err := Language.Set(r.Context(), w, Locale("en-MY")); err != nil {
			_ = anvilhttp.WriteError(w, r, err)
			return
		}
		if err := State.Set(r.Context(), w, models.StatusActive); err != nil {
			_ = anvilhttp.WriteError(w, r, err)
			return
		}
		w.WriteHeader(stdhttp.StatusNoContent)
	}), anvilhttp.HandleRaw(Read, func(w stdhttp.ResponseWriter, r *stdhttp.Request, _ anvilhttp.NoPath) {
		user, err := selected.Read(r)
		if err != nil {
			_ = anvilhttp.WriteError(w, r, err)
			return
		}
		locale, err := Language.Read(r)
		if err != nil {
			_ = anvilhttp.WriteError(w, r, err)
			return
		}
		state, err := State.Read(r)
		if err != nil {
			_ = anvilhttp.WriteError(w, r, err)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(Preferences{User: user, Locale: locale, State: state})
	}), anvilhttp.HandleRaw(Clear, func(w stdhttp.ResponseWriter, r *stdhttp.Request, _ anvilhttp.NoPath) {
		for _, err := range []error{selected.Clear(w), Language.Clear(w), State.Clear(w)} {
			if err != nil {
				_ = anvilhttp.WriteError(w, r, err)
				return
			}
		}
		w.WriteHeader(stdhttp.StatusNoContent)
	}),
	)
}
