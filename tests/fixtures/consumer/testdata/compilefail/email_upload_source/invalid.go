package invalid

import (
	"context"
	"github.com/alexchangmy/anvil/email"
	"strings"
)

func invalid(message email.Message) {
	_, _ = message.AttachUpload(context.Background(), strings.NewReader("not a captured upload"))
}
