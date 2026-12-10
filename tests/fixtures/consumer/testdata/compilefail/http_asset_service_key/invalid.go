package invalid

import (
	"github.com/alexchangmy/anvil/foundation"
	h "github.com/alexchangmy/anvil/http"
)

var bad = h.AssetsModule("assets", foundation.NewKey[*h.Server]("wrong"), h.DefaultAssetsConfig(h.DirectoryAssets("public")))
