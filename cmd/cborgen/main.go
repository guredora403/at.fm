package main

import (
	cbg "github.com/whyrusleeping/cbor-gen"

	atfm "github.com/guredora403/at.fm/api/atfm"
)

func main() {
	err := cbg.Gen{}.WriteMapEncodersToFile(
		"api/atfm/cbor_gen.go",
		"atfm",
		atfm.Nowplaying{},
		atfm.Nowplaying_TrackMetadata{},
		atfm.Nowplaying_TrackMetadata_Additional_info{},
		atfm.Listen{},
		atfm.Listen_TrackMetadata{},
		atfm.Listen_TrackMetadata_Additional_info{},
	)
	if err != nil {
		panic(err)
	}
}
