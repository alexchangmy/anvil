package httpsigned

import (
	"context"
	"time"

	"anvil.test/consumer/httpkernel"
	"anvil.test/consumer/models"

	"github.com/alexchangmy/anvil/clock"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/value"
)

// doc-example:begin signed-preview-inputs

// UserPath identifies the user whose preview link is signed.
//
//anvil:path pattern=/users/{user}
type UserPath struct {
	User model.ID[models.User]
}

// SearchInput retains the query values included in the signature.
//
//anvil:query
type SearchInput struct {
	User     model.ID[models.User]
	Search   value.Optional[string] `query:"q"`
	Statuses []models.Status        `query:"status"`
}

// doc-example:end signed-preview-inputs

type AvatarPath = httpkernel.AssetPath

func previewURL(ctx context.Context, keys anvilhttp.SigningKeys, applicationClock clock.Clock, publicOrigin anvilhttp.Origin, userID model.ID[models.User], expiresAt time.Time, Preview anvilhttp.Endpoint[UserPath, SearchInput, anvilhttp.NoBody, anvilhttp.NoContent]) (string, error) {
	// doc-example:begin http-signed-urls-1
	signer, err := anvilhttp.NewURLSigner(keys, applicationClock)
	if err != nil {
		return "", err
	}
	preview := anvilhttp.Signed(Preview, signer)
	return preview.URL(ctx, publicOrigin,
		UserPath{User: userID},
		SearchInput{
			User:     userID,
			Search:   value.Set("中文 + a/b"),
			Statuses: []models.Status{models.StatusActive},
		},
		expiresAt,
	)
	// doc-example:end http-signed-urls-1
}

func avatarURL(ctx context.Context, signer anvilhttp.URLSigner, publicOrigin anvilhttp.Origin, path AvatarPath, AvatarRoute anvilhttp.Route[AvatarPath]) (string, error) {
	// doc-example:begin http-signed-urls-2
	avatar := anvilhttp.SignRoute(AvatarRoute, signer)
	avatar = anvilhttp.ConfigureSignedRoute(avatar, anvilhttp.PermanentLinks())
	return anvilhttp.PermanentRouteURL(avatar, ctx, publicOrigin, path)
	// doc-example:end http-signed-urls-2
}
