package outbound

import (
	"bytes"
	"testing"

	"github.com/alexchangmy/anvil/encryption"
	store "github.com/alexchangmy/anvil/internal/webhookstore"
	"github.com/alexchangmy/anvil/model"
	"github.com/alexchangmy/anvil/secret"
)

// An application shows a signing secret once and then keeps only this envelope. A
// change of the format stops every delivery until each receiver has a new secret.
func TestStoredSigningSecretStaysReadable(t *testing.T) {
	key, err := encryption.ParseKey("primary", secret.New("AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8"))
	if err != nil {
		t.Fatal(err)
	}
	ring, err := encryption.NewKeyring(key.ID(), key)
	if err != nil {
		t.Fatal(err)
	}
	endpoint, err := model.ParseID[store.Endpoint]("0193fd8c-2075-7000-8000-000000000001")
	if err != nil {
		t.Fatal(err)
	}
	id, err := model.ParseID[store.Secret]("0193fd8c-2075-7000-8000-000000000002")
	if err != nil {
		t.Fatal(err)
	}
	stored := store.Secret{ID: id, EndpointID: endpoint, Ciphertext: "fg1:primary:yG_UomnE1k_cfKnXfrowvpW4PSJ5JEaC2-bMq061ayCQz6u3CzLJU2-nv8wysIldY7kkD_3SkiX0RmNEXK7-SwFnxvA6dmN942QPzCp-"}
	keys, err := (&Service{keys: ring}).decryptSecrets(t.Context(), []store.Secret{stored})
	if err != nil || len(keys) != 1 || !bytes.HasPrefix(keys[0], []byte{0, 1, 2, 3}) || len(keys[0]) != 32 {
		t.Fatal("a signing secret of an earlier release is not readable", err)
	}
}
