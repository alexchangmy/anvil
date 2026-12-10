package clientcontracts

import (
	"context"
	"io"
	"mime"
	"strconv"
	"time"

	"anvil.test/consumer/httpuploads"
	"github.com/alexchangmy/anvil/clock"
	anvilhttp "github.com/alexchangmy/anvil/http"
	"github.com/alexchangmy/anvil/secret"
)

// AccountRoute is the guarded account page; Continue redirects to it by name.
var AccountRoute = anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "account.show", Method: anvilhttp.GET, Access: anvilhttp.Guarded}, anvilhttp.StaticPath("/account"))

// Upsert declares two success statuses; the handler selects one of them.
var Upsert = func() anvilhttp.Endpoint[anvilhttp.NoPath, anvilhttp.NoQuery, Member, anvilhttp.Statused[Member]] {
	membersUpsertRoute := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "members.upsert", Method: anvilhttp.PUT, Access: anvilhttp.Public}, anvilhttp.StaticPath("/members/upsert"))
	return anvilhttp.DefineEndpoint(
		membersUpsertRoute,
		anvilhttp.EmptyQuery(), MemberBody(), anvilhttp.JSONResponses(MemberJSON(), 200, 201),
	)
}()

// Continue answers a form submission with a redirect to a named route.
var Continue = func() anvilhttp.Endpoint[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody, anvilhttp.Redirect] {
	sessionContinueRoute := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "session.continue", Method: anvilhttp.POST, Access: anvilhttp.Public}, anvilhttp.StaticPath("/continue"))
	return anvilhttp.DefineEndpoint(
		sessionContinueRoute,
		anvilhttp.EmptyQuery(), anvilhttp.EmptyBody(), anvilhttp.RedirectResponse(303),
	)
}()

// RawUpload streams a raw body of a declared media type, bounded to 64 KiB.
var RawUpload = func() anvilhttp.Endpoint[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.RawBody, httpuploads.UploadReply] {
	filesRawRoute := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "files.raw", Method: anvilhttp.POST, Access: anvilhttp.Public}, anvilhttp.StaticPath("/raw"))
	filesRawEndpoint := anvilhttp.DefineEndpoint(
		filesRawRoute,
		anvilhttp.EmptyQuery(), anvilhttp.RawRequestBody("application/octet-stream", "text/plain"), httpuploads.UploadReplyResponse(201),
	)
	return anvilhttp.ConfigureEndpoint(filesRawEndpoint, anvilhttp.Limits(rawLimits()))
}()

// MemberEvents streams typed server-sent events and resumes after Last-Event-ID.
var MemberEvents = func() anvilhttp.Endpoint[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody, anvilhttp.Events[Member]] {
	membersEventsRoute := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "members.events", Method: anvilhttp.GET, Access: anvilhttp.Public}, anvilhttp.StaticPath("/members/events"))
	membersEventsEndpoint := anvilhttp.DefineEndpoint(
		membersEventsRoute,
		anvilhttp.EmptyQuery(), anvilhttp.EmptyBody(), anvilhttp.EventStreamResponse(MemberJSON()),
	)
	return anvilhttp.ConfigureEndpoint(membersEventsEndpoint, anvilhttp.Timeout(time.Minute))
}()

// signedMember accepts expiring, permanent and origin-relative signed links; a
// mail client's utm_source decoration is ignored.
func signedMember(signer anvilhttp.URLSigner) anvilhttp.SignedEndpoint[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody, Member] {
	membersSignedRoute := anvilhttp.DefineRoute(anvilhttp.RouteSpec{ID: "members.signed", Method: anvilhttp.GET, Access: anvilhttp.Public}, anvilhttp.StaticPath("/members/signed"))
	membersSignedEndpoint := anvilhttp.DefineEndpoint(
		membersSignedRoute,
		anvilhttp.EmptyQuery(), anvilhttp.EmptyBody(), MemberResponse(200),
	)
	membersSignedSigned := anvilhttp.Signed(
		membersSignedEndpoint,
		signer,
	)
	membersSignedSigned = anvilhttp.ConfigureSigned(membersSignedSigned, anvilhttp.PermanentLinks())

	return anvilhttp.ConfigureSigned(membersSignedSigned, anvilhttp.IgnoredParameters("utm_source"))
}

// SignedLinks are the link forms a client receives from the server.
type SignedLinks struct {
	Absolute  string `json:"absolute"`
	Relative  string `json:"relative"`
	Permanent string `json:"permanent"`
	Decorated string `json:"decorated"`
}

// Links signs each link form for a server origin.
func (f Fixture) Links(ctx context.Context, origin anvilhttp.Origin) (SignedLinks, error) {
	endpoint := signedMember(f.signer)
	none, noQuery := anvilhttp.NoPath{}, anvilhttp.NoQuery{}
	expires := time.Now().Add(time.Hour)
	absolute, err := endpoint.URL(ctx, origin, none, noQuery, expires)
	if err != nil {
		return SignedLinks{}, err
	}
	relative, err := anvilhttp.RelativeEndpointURL(endpoint, ctx, none, noQuery, expires)
	if err != nil {
		return SignedLinks{}, err
	}
	permanent, err := anvilhttp.PermanentEndpointURL(endpoint, ctx, origin, none, noQuery)
	if err != nil {
		return SignedLinks{}, err
	}
	return SignedLinks{Absolute: absolute, Relative: relative, Permanent: permanent, Decorated: absolute + "&utm_source=mail"}, nil
}

func signingFixture() (anvilhttp.URLSigner, error) {
	// A fixed, non-secret fixture key for this loopback test only.
	keys, err := anvilhttp.NewSigningKeys(anvilhttp.SigningKey{ID: "fixture", Secret: secret.New("fixture-signing-key-material-0001")})
	if err != nil {
		return anvilhttp.URLSigner{}, err
	}
	return anvilhttp.NewURLSigner(keys, clock.System{})
}

func rawLimits() anvilhttp.EndpointLimits {
	limits := anvilhttp.DefaultEndpointLimits()
	limits.Raw.Bytes = 64 << 10
	return limits
}

func transportRoutes(signer anvilhttp.URLSigner) []anvilhttp.RouteRegistration {
	return []anvilhttp.RouteRegistration{
		signedMember(signer).Handle(func(context.Context, anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody]) (Member, error) {
			return Member{Display: "signed member"}, nil
		}),
		Upsert.Handle(func(_ context.Context, in anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, Member]) (anvilhttp.Statused[Member], error) {
			if in.Body.Display == "new" {
				return anvilhttp.Statused[Member]{Status: 201, Value: in.Body}, nil
			}
			return anvilhttp.Statused[Member]{Value: in.Body}, nil
		}),
		Continue.Handle(func(context.Context, anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody]) (anvilhttp.Redirect, error) {
			return anvilhttp.RedirectToRoute(AccountRoute, anvilhttp.NoPath{}), nil
		}),
		MemberEvents.Handle(func(context.Context, anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.NoBody]) (anvilhttp.Events[Member], error) {
			return anvilhttp.EventsFrom(func(ctx context.Context, sink *anvilhttp.EventSink[Member]) error {
				start := 1
				if last, ok := anvilhttp.LastEventID(ctx); ok {
					resumed, err := strconv.Atoi(last)
					if err != nil {
						return anvilhttp.BadRequest
					}
					start = resumed + 1
				}
				for index := start; index <= 3; index++ {
					event := anvilhttp.Event[Member]{ID: strconv.Itoa(index), Name: "member", Data: Member{Display: "member " + strconv.Itoa(index)}}
					if index == 3 {
						event.Retry = 1500 * time.Millisecond
					}
					if err := sink.Send(ctx, event); err != nil {
						return err
					}
				}
				return nil
			}), nil
		}),
		RawUpload.Handle(func(_ context.Context, in anvilhttp.Input[anvilhttp.NoPath, anvilhttp.NoQuery, anvilhttp.RawBody]) (httpuploads.UploadReply, error) {
			size, err := io.Copy(io.Discard, in.Body)
			if err != nil {
				return httpuploads.UploadReply{}, err
			}
			media, _, err := mime.ParseMediaType(string(in.Body.MediaType()))
			return httpuploads.UploadReply{Name: "raw", Bytes: size, DetectedType: media}, err
		}),
	}
}
