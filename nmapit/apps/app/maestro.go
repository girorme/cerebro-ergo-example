package app

import "ergo.services/ergo/act"

type Maestro struct {
	act.Actor
}

func (m *Maestro) Init(args ...any) error {
	m.Log().Info("maestro started")

	return nil
}
