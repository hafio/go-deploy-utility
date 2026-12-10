package kube

import "testing"

// TestObjectString: the lower-case kind, a slash and the name.
func TestObjectString(t *testing.T) {
	for _, c := range []struct {
		o    Object
		want string
	}{
		{Object{Kind: "Secret", Name: "db"}, "secret/db"},
		{Object{Kind: "deployment", Name: "web"}, "deployment/web"},
		{Object{Kind: "PubSubPlusEventBroker", Name: "Prod"}, "pubsubpluseventbroker/Prod"},
	} {
		if got := c.o.String(); got != c.want {
			t.Errorf("%+v.String() = %q, want %q", c.o, got, c.want)
		}
	}
}
