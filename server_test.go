package kernelparam

import (
	"os"
	"strings"
	"testing"

	"github.com/opencharly/sdk/plugintest"
	"github.com/opencharly/spec/spec"
)

func TestThePluginSeesTheKernelsParameters(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root may read every parameter")
	}
	type check = map[string]any
	venue := plugintest.NewVenue("")
	plugin := plugintest.Start(t, "./cmd/serve", venue)
	for _, c := range []struct {
		name string
		with check
		want string // "" passes, "error" sees nothing, and any other text is what the failed check says
	}{
		{"kernel.ostype", check{}, ""},
		{"kernel.ostype", check{"present": false}, "has the parameter"},
		{"kernel.ostype", check{"value": check{"equals": "Linux"}}, ""},
		{"kernel.ostype", check{"value": check{"equals": "Hurd"}}, `is "Linux": expected exactly "Hurd"`},
		{"kernel.pid_max", check{"value": check{"gt": 300}}, ""},
		{"kernel.pid_max", check{"value": check{"lt": 300}}, "kernel.pid_max is "},

		{"kernel.charly_absent", check{}, "has no parameter"},
		{"kernel.charly_absent", check{"present": false}, ""},
		{"kernel.charly_absent", check{"value": check{"not": check{"equals": 1}}}, "has no parameter"},
		{"net.ipv4", check{"present": false}, ""},                          // a group of parameters
		{"kernel.ostype; echo present; exit", check{"present": false}, ""}, // a name is never a command

		{"net.ipv4.route.flush", check{}, ""}, // it may only be written
		{"net.ipv4.route.flush", check{"present": false}, "has the parameter"},
		{"net.ipv4.route.flush", check{"value": check{"not": check{"equals": 1}}}, "error"},
	} {
		input := check{"name": c.name, "present": true}
		for k, v := range c.with {
			input[k] = v
		}
		seen, failed := plugintest.Check(t.Context(), t, plugin, "kernel_param", input, check{"run_as": "daemon"})
		switch {
		case c.want == "error":
			if !strings.HasPrefix(failed, "unavailable: "+c.name) {
				t.Errorf("%s %v: observed %+v, error %q; want an error with the name", c.name, c.with, seen, failed)
			}
		case failed != "" || (seen.ExitStatus == 0) != (c.want == "") || !strings.Contains(seen.Stdout+seen.Stderr, c.want):
			t.Errorf("%s %v: observed %+v, error %q; want %q", c.name, c.with, seen, failed, c.want)
		}
		if asked := venue.Asked(); len(asked) != 1 || asked[0].Run_as != "daemon" || asked[0].Identity != "" {
			t.Errorf("the venue was asked for %+v, want one command as daemon in the check's own venue", asked)
		}
	}
}

func TestANameIsWrittenAsSysctlTakesIt(t *testing.T) {
	for name, want := range map[string]string{
		"kernel.ostype":                   "./kernel/ostype",
		"net.ipv4.conf.eth0/1.forwarding": "./net/ipv4/conf/eth0.1/forwarding",
	} {
		if got := path(spec.Text(name)); got != want {
			t.Errorf("%s: %s, want %s", name, got, want)
		}
	}
}

func TestThePluginRefusesWhatHasNoResult(t *testing.T) {
	plugin := plugintest.Start(t, "./cmd/serve", plugintest.NewVenue("venue shell does not serve exec"))
	absent := map[string]any{"name": "kernel.charly_absent", "present": false}
	if seen, failed := plugintest.Check(t.Context(), t, plugin, "kernel_param", absent, nil); !strings.HasPrefix(failed, "invalid: ") {
		t.Errorf("without exec: observed %+v, error %q", seen, failed)
	}
	if seen, failed := plugintest.Check(t.Context(), t, plugin, "port", absent, nil); !strings.HasPrefix(failed, "invalid: ") {
		t.Errorf("a call for another verb was served: %+v, error %q", seen, failed)
	}
	absent["value"] = map[string]any{"equals": 1}
	if seen, failed := plugintest.Check(t.Context(), t, plugin, "kernel_param", absent, nil); !strings.HasPrefix(failed, "invalid: ") {
		t.Errorf("an absent parameter with a value: observed %+v, error %q", seen, failed)
	}
}
