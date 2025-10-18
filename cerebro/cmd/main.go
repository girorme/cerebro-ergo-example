package main

import (
	"cerebro/apps/app"
	"flag"
	"time"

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
	flag.StringVar(&OptionNodeName, "name", "cerebro@localhost", "node name")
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

	// starting cerebro
	node, err := ergo.StartNode("cerebro@localhost", nodeOptions)
	if err != nil {
		panic(err)
	}

	node.Log().Info("Cerebro token: %s", nodeOptions.Network.Cookie)

	// start pipe to talk with nmapit
	node.SpawnRegister(gen.Atom("pipe"), app.Factory_Pipe, gen.ProcessOptions{})

	node.Wait()
}
