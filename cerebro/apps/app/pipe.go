package app

import (
	"time"

	"ergo.services/ergo/act"
	"ergo.services/ergo/gen"
)

type Pipe struct {
	act.Actor
}

func Factory_Pipe() gen.ProcessBehavior {
	return &Pipe{}
}

func (p *Pipe) Init(args ...any) error {
	p.Log().Info("pipe process started")
	p.SendAfter(p.PID(), "call_nmapit", 1*time.Second)
	return nil
}

func (p *Pipe) HandleMessage(from gen.PID, message any) error {
	p.Log().Info("pipe got message from %s: %v", from, message)
	nmapIt := gen.ProcessID{Name: "pool", Node: "nmapit@localhost"}
	p.Log().Info("sending message to nmapit process %s", nmapIt)

	for i := 0; i < 10; i++ {
		if err := p.Send(nmapIt, "foo"); err != nil {
			p.Log().Error("error sending message to nmapit: %v", err)
			return nil
		}
	}

	return nil
}
