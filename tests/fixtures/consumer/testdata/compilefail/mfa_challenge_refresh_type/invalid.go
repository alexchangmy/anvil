package invalid

import h "github.com/alexchangmy/anvil/http"

func wrong(refresh h.RefreshCredential) { _ = h.MFATOTPRequest{Challenge: refresh} }
