# plugin-kernel-param

The `kernel_param` check verb: whether the kernel of the place the check runs in has a parameter, and its value.

## What it provides

- `verb:kernel_param` — takes the `name` of a parameter, and `present`, which is `true` unless the check
  writes `false`. The check passes when the kernel has the parameter, or, with `present: false`, when it does
  not.
- `value` compares the parameter's value, with a comparison such as `equals`, `ge` or `matches`.

The name is the one `sysctl` takes: a dot stands between its parts, and a slash stands for a dot inside a part,
as in `net.ipv4.conf.eth0/1.forwarding`. A group such as `net.ipv4` is no parameter.

The verb needs a shell and `cat` where the check runs, and no `sysctl`. When the value cannot be read, because
only root may or because the parameter can only be written, the check ends with an error and never with a result.

A container has the kernel of its host. A check in a container therefore sees the host's value, except for the
parameters the container has of its own, such as those of its network.

## Use it

The verb is built into charly, so a check in a candy or a deployment names only the parameter:

```yaml
- check: the machine forwards packets
  kernel_param: {name: net.ipv4.ip_forward, value: {equals: 1}}

- check: enough connections can wait
  kernel_param: {name: net.core.somaxconn, value: {ge: 4096}}
```

Full reference: https://opencharly.ai/reference/plugin/github-com-opencharly-plugin-kernel-param/plugin-kernel-param/

## OpenCharly

**The hive coding tool for you and your agents.**

- Documentation: https://opencharly.ai
- Development happens in the [opencharly/opencharly](https://github.com/opencharly/opencharly) umbrella: its README is the development setup, its `AGENTS.md` is the rulebook.
- Issues: file them in this repository, through the org issue form.
