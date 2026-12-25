package encrypted_test

import (
	"database/sql/driver"
	"testing"

	"github.com/alexchangmy/anvil/database/encrypted"
	"github.com/alexchangmy/anvil/encryption"
	"github.com/alexchangmy/anvil/secret"
)

// Applications store these envelopes in their tables. A change of the purpose or of
// the binding of a table, column and primary key makes every encrypted column unreadable.
func TestStoredFieldsStayReadable(t *testing.T) {
	key, err := encryption.ParseKey("primary", secret.New("AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8"))
	if err != nil {
		t.Fatal(err)
	}
	ring, err := encryption.NewKeyring(key.ID(), key)
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range []struct {
		key    driver.Value
		stored string
	}{
		{"0193fd8c-2075-7000-8000-000000000001", "fg1:primary:5RVUbpfEX5dtuhmQ9MsVLxQM9xPqOmDd5jm7UnENzJWrPXrkaV57qw"},
		{int64(7), "fg1:primary:YbkmJ22pai-U1erE-RHGTryzRBRgDOYjZbMx_9J0XOwgrJIu36VBTg"},
		{[]byte{0x0a, 0xff}, "fg1:primary:oNdXg2bcU44EBoUkZHh0z_W19tlUcr0NFg0FU7Jtp74ktOSyY4cNjw"},
	} {
		field, err := encrypted.TextCodec().Decode(row.stored)
		if err != nil {
			t.Fatal(err)
		}
		field, err = field.Open(t.Context(), ring, binding(t, "accounts", "token", row.key))
		if err != nil || field.Reveal() != "stored value" {
			t.Errorf("a field of an earlier release is not readable with a %T key: %v", row.key, err)
		}
	}
}
