package actions

import (
	"net/url"
	"strings"
)

// DelistHref replaces {target} in a blocklist removal URL with the encoded monitor address.
func DelistHref(delistURL, target string) string {
	if delistURL == "" || target == "" {
		return ""
	}
	return strings.ReplaceAll(delistURL, "{target}", url.QueryEscape(target))
}
