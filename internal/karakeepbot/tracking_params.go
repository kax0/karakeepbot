package karakeepbot

import (
	"net/url"
	"slices"
	"strings"
)

// trackingParams are query parameters that only identify the campaign or the
// person sharing the link, on any site.
var trackingParams = []string{
	"fbclid", "mibextid", "sfnsn", // Facebook
	"igsh", "igshid", // Instagram
	"dclid", "gbraid", "gclid", "wbraid", // Google Ads
	"mc_cid", "mc_eid", // Mailchimp
	"msclkid", "ttclid", "twclid", "yclid", // Microsoft, TikTok, X and Yandex Ads
}

// siteTrackingParams are tracking parameters whose names are too generic to be
// removed from other sites.
var siteTrackingParams = map[string][]string{
	"open.spotify.com": {"si"},
	"twitter.com":      {"a", "ref_src", "ref_url", "s", "t"},
	"x.com":            {"a", "ref_src", "ref_url", "s", "t"},
	"youtu.be":         {"si"},
	"youtube.com":      {"si"},
}

// removeTrackingParams returns the link without its tracking parameters. The
// rest of the link is kept as written.
func removeTrackingParams(link string) string {
	u, err := url.Parse(link)
	if err != nil || u.RawQuery == "" {
		return link
	}

	host := u.Hostname()
	for _, prefix := range []string{"www.", "m.", "mobile.", "music."} {
		host = strings.TrimPrefix(host, prefix)
	}
	siteParams := siteTrackingParams[host]

	params := strings.Split(u.RawQuery, "&")
	kept := slices.DeleteFunc(slices.Clone(params), func(param string) bool {
		name, _, _ := strings.Cut(param, "=")
		return strings.HasPrefix(name, "utm_") || slices.Contains(trackingParams, name) || slices.Contains(siteParams, name)
	})
	if len(kept) == len(params) {
		return link
	}

	u.RawQuery = strings.Join(kept, "&")
	return u.String()
}
