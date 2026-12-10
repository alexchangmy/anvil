package invalid

import h "github.com/alexchangmy/anvil/http"

var bad = h.AssetsConfig{Media: map[h.AssetExtension]h.MediaType{".css": 12}}
