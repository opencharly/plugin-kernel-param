// Package kernelparam is the `kernel_param` check verb: it observes whether the kernel of the place the check
// runs in has a parameter, and its value (D-VERB-6).
//
// One server serves it in both places a plugin runs: core calls NewServer in its own process for
// the copy its binary carries, and cmd/serve starts the same server as a process of its own
// (D-CORE-4, D-PROTO-3).
package kernelparam

import (
	"context"
	"embed"
	"fmt"
	"strings"

	"github.com/opencharly/plugin-kernel-param/params"
	"github.com/opencharly/sdk"
	"github.com/opencharly/sdk/kit"
	"github.com/opencharly/spec/callerror"
	"github.com/opencharly/spec/matchers"
	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/shellquote"
	"github.com/opencharly/spec/spec"
)

//go:embed cue.mod schema
var module embed.FS

// NewServer is the plugin's method-table server.
func NewServer() pb.CharlyServer {
	return sdk.NewVerbServer("github.com/opencharly/plugin-kernel-param", module, "schema", "kernel_param", observe)
}

// path is a parameter's file below /proc/sys. sysctl(8) takes a dot between the parts of a name and a slash
// for a dot inside one, as in net.ipv4.conf.eth0/1.forwarding.
func path(name spec.Text) string {
	return "./" + strings.NewReplacer(".", "/", "/", ".").Replace(string(name))
}

func observe(ctx context.Context, check *sdk.VerbCheck, in params.KernelParamCheck) (spec.CheckOutput, error) {
	if !in.Present && in.Value.Op != "" {
		return spec.CheckOutput{}, callerror.Errorf("invalid", "a parameter that must not exist has no value to compare: write present or value")
	}
	// A directory is a group of parameters and no parameter. Each may be listed by everyone, so [ -f ] is
	// false only for what is not there.
	print := "echo present"
	if in.Value.Op != "" {
		print += ` && cat "$path"`
	}
	script := "path=" + shellquote.ShellQuote(path(in.Name)) + `; cd /proc/sys && if [ -f "$path" ]; then ` + print + "; else echo absent; fi"
	stdout, stderr, exit, err := check.Run(ctx, script)
	if err != nil {
		return spec.CheckOutput{}, err
	}
	state, value, _ := strings.Cut(stdout, "\n")
	if exit != 0 || state != "present" && state != "absent" {
		return spec.CheckOutput{}, callerror.Errorf("unavailable", "%s: %s", in.Name, strings.TrimSpace(stderr))
	}
	seen := fmt.Sprintf("the kernel has no parameter %s", in.Name)
	if state == "present" {
		seen = fmt.Sprintf("the kernel has the parameter %s", in.Name)
	}
	if in.Value.Op != "" && state == "present" {
		seen = fmt.Sprintf("%s is %q", in.Name, strings.TrimSuffix(value, "\n"))
		if err := matchers.Match(value, in.Value); err != nil {
			return kit.Failf("%s: %s", seen, err), nil
		}
	}
	if (state == "present") != in.Present {
		return kit.Failf("%s", seen), nil
	}
	return kit.Observe(seen), nil
}
