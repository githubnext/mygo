//go:build service

package main

import "github.com/egoist/mygo"

type pings struct{}

func (pings) Ping() string { return "pong" }

var plugin = mygo.Plugin{Name: "size", Service: mygo.NewService(pings{})}
