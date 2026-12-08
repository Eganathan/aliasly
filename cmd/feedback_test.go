package cmd

import (
	"net/url"
	"testing"
)

func TestFeedbackURL(t *testing.T) {
	for _, c := range []struct {
		idea  bool
		label string
	}{{false, "bug"}, {true, "enhancement"}} {
		link, err := url.Parse(feedbackURL("a & b", c.idea))
		if err != nil {
			t.Fatal(err)
		}
		q := link.Query()
		if q.Get("title") != "a & b" || q.Get("labels") != c.label {
			t.Errorf("idea=%v: title %q, label %q", c.idea, q.Get("title"), q.Get("labels"))
		}
	}
}
