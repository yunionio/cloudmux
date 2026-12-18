package google

import (
	"reflect"
	"testing"
)

func TestGcpFirewallPorts(t *testing.T) {
	cases := []struct {
		in   string
		want []string
	}{
		{in: "", want: nil},
		{in: "22", want: []string{"22"}},
		{in: "100-200", want: []string{"100-200"}},
		{in: "10,20,30", want: []string{"10", "20", "30"}},
		{in: "80,443-445", want: []string{"80", "443-445"}},
		{in: "10, 20, 30", want: []string{"10", "20", "30"}},
	}
	for _, c := range cases {
		got := gcpFirewallPorts(c.in)
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("gcpFirewallPorts(%q) = %#v, want %#v", c.in, got, c.want)
		}
	}
}
