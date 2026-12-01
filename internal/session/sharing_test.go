package session

import "testing"

func TestSharedWith(t *testing.T) {
	cases := []struct {
		sharing   *Sharing
		byDefault bool
		want      bool
	}{
		{nil, true, true},
		{nil, false, false},
		{&Sharing{Off: true}, true, false},
		{&Sharing{Devices: []string{"a"}}, false, true},
		{&Sharing{Devices: []string{"b"}}, true, false},
		{&Sharing{}, false, true},
	}
	for i, c := range cases {
		if got := SharedWith(c.sharing, "a", c.byDefault); got != c.want {
			t.Errorf("case %d: got %v", i, got)
		}
	}
}
