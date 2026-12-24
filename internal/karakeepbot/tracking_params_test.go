package karakeepbot

import "testing"

func TestRemoveTrackingParams(t *testing.T) {
	tests := []struct {
		link string
		want string
	}{
		{"https://x.com/user/status/1?a=1mKc01&s=09", "https://x.com/user/status/1"},
		{"https://mobile.twitter.com/user/status/1?t=abc", "https://mobile.twitter.com/user/status/1"},
		{"https://github.com/user/repo?fbclid=Iw_aem-1&sfnsn=scwspmo", "https://github.com/user/repo"},
		{"https://example.com/post?utm_source=x&id=7&utm_medium=social#top", "https://example.com/post?id=7#top"},
		{"https://www.youtube.com/watch?v=abc&si=xyz&t=42", "https://www.youtube.com/watch?v=abc&t=42"},
		// Generic names are kept on other sites
		{"https://example.com/?s=search&t=1&a=b&si=c", "https://example.com/?s=search&t=1&a=b&si=c"},
		{"https://github.com/user/repo?tab=readme-ov-file", "https://github.com/user/repo?tab=readme-ov-file"},
		// The remaining parameters keep their order and encoding
		{"https://example.com/?z=a+b&gclid=1&a=%2f", "https://example.com/?z=a+b&a=%2f"},
		{"https://example.com", "https://example.com"},
	}

	for _, test := range tests {
		if got := removeTrackingParams(test.link); got != test.want {
			t.Errorf("For input %q to removeTrackingParams(), expected %q, but got %q", test.link, test.want, got)
		}
	}
}
