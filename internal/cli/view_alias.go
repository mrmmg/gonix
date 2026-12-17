package cli

import (
	"github.com/mrmmg/gonix/internal/nginx"
	"github.com/mrmmg/gonix/internal/view"
)

// The JSON shapes live in internal/view, shared with the web panel.
type (
	hostJSON     = view.Host
	proxyJSON    = view.Proxy
	locationJSON = view.Location
	redirectJSON = view.Redirect
	sslJSON      = view.SSL
	certbotJSON  = view.Certbot
)

func toHostJSON(h nginx.ListedHost) hostJSON     { return view.ToHost(h) }
func toCertbotJSON(certPath string) *certbotJSON { return view.ToCertbot(certPath) }
