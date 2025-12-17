package comms

import "mst/sublinear/utils"

// data sent from a child to a parent node.
type Request struct {
	SrcID         int32
	NoMoreUpdates bool
	Edges         []*utils.Edge
	FragmentIds   map[int32]int32
	ReplyChan     chan *Update // channel to receive the response for this specific request
}

// response sent from a parent to a child.
type Update struct {
	Updates map[int32]int32
}