package bootstrap

import (
	"context"
	"image/color"

	"github.com/alexchangmy/anvil/application"
	"github.com/alexchangmy/anvil/auth"
	"github.com/alexchangmy/anvil/cache"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/imaging"
	"github.com/alexchangmy/anvil/keyspace"
	"github.com/alexchangmy/anvil/storage"
	"github.com/alexchangmy/anvil/validation"
)

// doc-example:begin profile-response

//anvil:dto http=response
type Profile struct {
	Name string `json:"name"`
	Kind string `json:"kind"`
}

// doc-example:end profile-response

//anvil:multipart http=body
type UploadInput struct{ Image anvilhttp.UploadedFile }

//anvil:dto http=response
type UploadResult struct {
	Key   storage.ObjectKey `json:"key"`
	Bytes int64             `json:"bytes"`
	Width int               `json:"width"`
}

var OperatorRead = auth.DefineAccessScope[Operator]("operator.read")
var AvatarWrite = auth.DefineAccessScope[Member]("avatar.write")

var profiles = cache.Define("bootstrap.profiles", keyspace.StringKeys[string](), cache.JSON[Profile]())

// The configured engine applies the same declaration to ordinary HTTP uploads.
// Contain enlarges small uploads, preserves aspect ratio and pads a square avatar.
var avatar = imaging.NewPlan().
	Contain(32, 32, color.NRGBA{R: 255, G: 255, B: 255, A: 255}, imaging.Center).
	Format(imaging.PNG)

type MemberProfileInput = anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody]

func profileEndpoint(id anvilhttp.RouteID, path string, method anvilhttp.Method) anvilhttp.Endpoint[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody, Profile] {
	idRoute := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: id, Method: method, Access: anvilhttp.Guarded}, anvilhttp.StaticPath(path))

	return anvilhttp.DefineEndpoint(idRoute, anvilhttp.EmptyQuery(), anvilhttp.EmptyBody(), ProfileResponse(200))
}
func Routes(settings Settings, services application.Services) ([]anvilhttp.RouteRegistration, error) {
	db, err := services.Database()
	if err != nil {
		return nil, err
	}
	store, err := services.Cache()
	if err != nil {
		return nil, err
	}
	disk, err := services.Disk()
	if err != nil {
		return nil, err
	}
	images, err := services.Image()
	if err != nil {
		return nil, err
	}
	cached, err := profiles.Bind(store)
	if err != nil {
		return nil, err
	}
	members, operators, err := actors(settings, db)
	if err != nil {
		return nil, err
	}

	bootstrapMemberEndpoint := profileEndpoint("bootstrap.member", "/api/member", anvilhttp.GET)

	member := anvilhttp.Authenticated(bootstrapMemberEndpoint, members, members.AnyActor()).Handle(func(ctx context.Context, actor Member, _ MemberProfileInput) (Profile, error) {
		return cached.Remember(ctx, actor.ID.String(), cache.Forever(), func(context.Context) (Profile, error) {
			return Profile{Name: settings.Greeting + " " + actor.Name, Kind: "member"}, nil
		})
	})

	operatorScopes, err := auth.NewAccessScopes(OperatorRead)
	if err != nil {
		return nil, err
	}
	avatarScopes, err := auth.NewAccessScopes(AvatarWrite)
	if err != nil {
		return nil, err
	}
	bootstrapOperatorEndpoint := profileEndpoint("bootstrap.operator", "/api/operator", anvilhttp.POST)

	operator := anvilhttp.Authenticated(bootstrapOperatorEndpoint, operators, anvilhttp.AllOf(anvilhttp.Scopes(operatorScopes))).Handle(func(_ context.Context, actor Operator, _ MemberProfileInput) (Profile, error) {
		return Profile{Name: actor.Department, Kind: "operator"}, nil
	})

	bootstrapAvatarRoute := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "bootstrap.avatar", Method: anvilhttp.POST, Access: anvilhttp.Guarded}, anvilhttp.StaticPath("/api/avatar"))
	upload := anvilhttp.DefineEndpoint(bootstrapAvatarRoute, anvilhttp.EmptyQuery(), UploadInputBody(""), UploadResultResponse(201))
	upload = anvilhttp.ValidateBody(upload, validation.Rules(UploadInputValidationFields().Image, validation.FileMaxSize[anvilhttp.UploadedFile](1<<20), validation.FileContentTypes[anvilhttp.UploadedFile]("image/png")))

	saved := anvilhttp.Authenticated(upload, members, anvilhttp.AllOf(anvilhttp.Scopes(avatarScopes))).Handle(func(ctx context.Context, actor Member, input anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, UploadInput]) (UploadResult, error) {
		reader, err := input.Body.Image.Open(ctx)
		if err != nil {
			return UploadResult{}, err
		}
		defer reader.Close()
		result, err := images.Process(ctx, reader, avatar)
		if err != nil {
			return UploadResult{}, err
		}
		key, err := storage.ParseKey("avatars/" + actor.ID.String() + ".png")
		if err != nil {
			return UploadResult{}, err
		}
		if _, err = disk.Put(ctx, key, result.Reader(), storage.PutOptions{ContentType: storage.MediaType("image/png"), Condition: storage.IfAbsent()}); err != nil {
			return UploadResult{}, err
		}
		return UploadResult{Key: key, Bytes: result.Size(), Width: result.Info().Width}, nil
	})
	return []anvilhttp.RouteRegistration{
		member,
		operator,
		saved,
	}, nil
}
