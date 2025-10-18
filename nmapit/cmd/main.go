package main

import (
	"flag"
	"time"

	"nmapit/apps/app"

	"ergo.services/ergo"
	"ergo.services/ergo/gen"
	"ergo.services/ergo/lib"
	"ergo.services/logger/colored"
)

var (
	OptionNodeName   string
	OptionNodeCookie string
)

func init() {
	flag.StringVar(&OptionNodeName, "name", "nmapit@localhost", "node name")
	flag.StringVar(&OptionNodeCookie, "cerebro-secret-cookie", lib.RandomString(16), "a secret cookie for the network messaging")
}

func main() {
	var nodeOptions gen.NodeOptions

	// disable default logger to get rid of multiple logging to the os.Stdout
	nodeOptions.Log.DefaultLogger.Disable = true

	// add logger "colored".
	optionColored := colored.Options{TimeFormat: time.DateTime}
	loggerColored, err := colored.CreateLogger(optionColored)
	if err != nil {
		panic(err)
	}
	nodeOptions.Log.Loggers = append(nodeOptions.Log.Loggers, gen.Logger{Name: "cl", Logger: loggerColored})

	// set network cookie
	nodeOptions.Network.Cookie = "cerebro-secret-cookie"

	apps := []gen.ApplicationBehavior{
		app.CreateApp(),
	}
	nodeOptions.Applications = apps

	// starting nmapit
	node, err := ergo.StartNode(gen.Atom(OptionNodeName), nodeOptions)
	if err != nil {
		panic(err)
	}

	node.Wait()
}
