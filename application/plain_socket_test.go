package application_test

import (
	"context"
	"errors"
	stdhttp "net/http"
	"testing"

	"github.com/alexchangmy/anvil/application"
	"github.com/alexchangmy/anvil/fault"
	"github.com/alexchangmy/anvil/foundation"
	h "github.com/alexchangmy/anvil/http"
	client "github.com/alexchangmy/anvil/testkit/websocket"
	"github.com/alexchangmy/anvil/websocket"
	"github.com/alexchangmy/anvil/websocket/plain"
	ws "github.com/coder/websocket"
)

func TestPlainSocketsCoexistWithSharedAndDedicatedHub(t *testing.T) {
	type running struct {
		app     *application.App
		address string
	}
	start := func(shared bool) running {
		t.Helper()
		s := realtimeSettings()
		s.Features.Observability.Enabled = true
		s.Realtime.Enabled, s.Realtime.Shared = true, shared
		s.Realtime.HTTP.Address = "127.0.0.1:0"
		channel := websocket.Public[struct{}]("updates", websocket.DefineRooms(h.StringPath[string]()))
		app, err := application.New(s, quiet()).HTTP(func(application.Services) ([]h.RouteRegistration, error) {
			route := h.DefineRoute(h.RouteSpec{ID: "workers.connect", Method: h.GET, Access: h.Public}, h.StaticPath("/workers/connect"))
			desc := sharedNoteJSON()
			return []h.RouteRegistration{h.HandlePlainWebSocket(route, guestAdmission(), plain.DefaultLimits(), desc, desc, SharedNote{"invalid"}, func(ctx context.Context, _ h.NoQuery, c plain.Conn[SharedNote, SharedNote]) error {
				in, err := c.Read()
				if err != nil {
					return err
				}
				if err := c.Send(ctx, in); err != nil {
					return err
				}
				<-ctx.Done()
				return nil
			})}, nil
		}).Realtime(func(application.Services) (application.RealtimeDeclarations, error) {
			return application.RealtimeDeclarations{Channels: []websocket.Registration{websocket.Register(channel)}}, nil
		}).Build(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		kernels := []foundation.KernelKind{foundation.HTTP}
		if !shared {
			kernels = append(kernels, foundation.WebSocket)
		}
		ctx, cancel := context.WithCancel(t.Context())
		done := make(chan error, 1)
		t.Cleanup(func() {
			cancel()
			if err := <-done; err != nil {
				t.Error(err)
			}
		})
		go func() { done <- app.RunKernels(ctx, kernels...) }()
		addr, err := app.HTTPReady(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		hub, err := app.RealtimeReady(t.Context())
		if err != nil || (hub == addr) != shared {
			t.Fatal("realtime listener ownership", err)
		}
		peer, err := client.Dial(t.Context(), "ws://"+hub+s.Realtime.Path, stdhttp.Header{"Origin": []string{"http://" + hub}}, 64<<10)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { peer.Close() })
		if err := peer.Send(t.Context(), websocket.Request{Version: websocket.ProtocolVersion, Action: websocket.Subscribe, ID: "join", Channel: channel.ID()}); err != nil {
			t.Fatal(err)
		}
		if msg, err := peer.Receive(t.Context()); err != nil || msg.Type != websocket.Subscribed {
			t.Fatal("hub subscription failed", err)
		}
		return running{app, addr}
	}
	connect := func(app running) {
		t.Helper()
		c, _, err := ws.Dial(t.Context(), "ws://"+app.address+"/workers/connect", nil)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = c.CloseNow() })
		data := []byte(`{"text":"hello"}`)
		if err := c.Write(t.Context(), ws.MessageText, data); err != nil {
			t.Fatal(err)
		}
		kind, reply, err := c.Read(t.Context())
		if err != nil || kind != ws.MessageText || string(reply) != string(data) {
			t.Fatal("worker exchange failed", err)
		}
	}
	owners := func(app running) float64 {
		t.Helper()
		for _, s := range app.app.Observability().CollectSamples() {
			if s.Name == "anvil_plain_socket_owners" {
				return s.Value
			}
		}
		t.Fatal("missing prepared listener collector")
		return -1
	}
	shared, dedicated := start(true), start(false)
	connect(shared)
	if owners(shared) != 1 || owners(dedicated) != 0 {
		t.Fatal("applications shared socket ownership")
	}
	connect(dedicated)
	if owners(shared) != 1 || owners(dedicated) != 1 {
		t.Fatal("dedicated admission affected another app")
	}
}

func TestConfiguredPlainCaptureOverlap(t *testing.T) {
	routes := func(application.Services) ([]h.RouteRegistration, error) {
		route := h.DefineRoute(h.RouteSpec{ID: "workers.connect", Method: h.GET, Access: h.Public}, h.StaticPath("/workers/connect"))
		desc := sharedNoteJSON()
		return []h.RouteRegistration{h.HandlePlainWebSocket(route, guestAdmission(), plain.DefaultLimits(), desc, desc, SharedNote{"invalid"}, func(context.Context, h.NoQuery, plain.Conn[SharedNote, SharedNote]) error { return nil })}, nil
	}
	for _, prefix := range []string{"/workers", "/callbacks"} {
		app, err := application.New(captureSettings(), quiet()).HTTP(routes).CaptureWebhooks(capturePrefix(t, prefix)).Build(t.Context())
		if err == nil {
			t.Cleanup(func() { stop(t, app) })
		}
		if prefix == "/workers" && !errors.Is(err, fault.Invalid) || prefix == "/callbacks" && err != nil {
			t.Fatal("incorrect capture overlap decision", prefix, err)
		}
	}
}

func guestAdmission() h.PlainAdmission[h.NoQuery, h.NoQuery] {
	return h.PlainAdmission[h.NoQuery, h.NoQuery]{Headers: h.EmptyQuery(), Admit: func(context.Context, h.NoQuery) (h.NoQuery, error) { return h.NoQuery{}, nil }}
}
