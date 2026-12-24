package kernelparam

import (
	"testing"

	"github.com/opencharly/sdk/plugintest"
)

func TestTheSchemaTakesANameAndItsValue(t *testing.T) {
	plugintest.Schema(t, map[string]map[string]bool{"#KernelParamCheck": {
		`{"name":"kernel.ostype"}`:                                   true,
		`{"name":"net.ipv4.conf.eth0/1.forwarding","present":false}`: true,
		`{"name":"net.core.somaxconn","value":{"ge":4096}}`:          true,
		`{"name":"net.core.somaxconn","value":4096}`:                 false,
		`{"name":""}`:                               false,
		`{"value":{"equals":1}}`:                    false,
		`"kernel.ostype"`:                           false,
		`{"name":"kernel.ostype","present":1}`:      false,
		`{"name":"kernel.ostype","phase":"ready"}`:  false,
		`{"kernel_param":{"name":"kernel.ostype"}}`: false,
	}})
}
