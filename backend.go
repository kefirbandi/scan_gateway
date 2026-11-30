package main

type Backend interface {
	Scan() ([]byte, error)
}

type Factory func(options map[string]any) (Backend, error)

var registry = map[string]Factory{
	"dummy":         newDummy,
	"file":          newFile,
	"naps2_profile": newNaps2Profile,
}
