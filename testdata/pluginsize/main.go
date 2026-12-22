// Command pluginsize is an app that uses a plugin, for TestPluginSize to
// look at what it links. With the tag "service" its plugin has a service.
package main

import (
	"fmt"

	"github.com/egoist/mygo"
)

// part is what an app has many of: a type in an interface, with a method
// that nothing calls.
type part struct{ n int }

//go:noinline
func (p *part) NobodyCallsThis() string { return fmt.Sprint("nobody", p.n) }

var parts []any

func main() {
	parts = append(parts, &part{1})
	mygo.Use(plugin)
	fmt.Println(parts...)
	_ = mygo.App.Run()
}
