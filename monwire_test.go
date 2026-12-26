package monwire

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestAPIMismatchNamesBothSides(t *testing.T) {
	for _, tc := range []struct {
		peer Health
		want bool
	}{
		{Health{}, false},
		{Health{API: 3, MinPeerAPI: 1}, false},
		{Health{API: 4, MinPeerAPI: 3}, false},
		{Health{API: 4, MinPeerAPI: 4}, true},
		{Health{API: 1, MinPeerAPI: 1}, true},
	} {
		got := tc.peer.APIMismatch("self", 3, 2)
		if (got != "") != tc.want {
			t.Errorf("%+v: %q", tc.peer, got)
		}
		if got != "" && !strings.Contains(got, "this self speaks 3 and drives 2 or newer") {
			t.Errorf("%+v: %q does not name this side", tc.peer, got)
		}
	}
}

func TestHealthLeavesOutWhatASideDoesNotHave(t *testing.T) {
	b, err := json.Marshal(Health{App: "x", Status: "ok", Version: "1", API: 2, MinPeerAPI: 1})
	if err != nil {
		t.Fatal(err)
	}
	if got := string(b); strings.Contains(got, "gallerydl_version") || !strings.Contains(got, `"api":2`) {
		t.Errorf("health = %s", got)
	}
}
