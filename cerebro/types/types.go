package types

import "ergo.services/ergo/net/edf"

type NmapitScanRequest struct {
	Foo string
}

func init() {
	if err := edf.RegisterTypeOf(NmapitScanRequest{}); err != nil {
		panic(err)
	}
}
