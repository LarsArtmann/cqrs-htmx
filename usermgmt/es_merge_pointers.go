package usermgmt

import "github.com/larsartmann/go-cqrs-lite/id/v4"

// mergePointers is the merge index of one aggregate kind: for every stream a
// merge retired, the survivor that merge pointed at. A retired row leaves its
// read model, so the pointer is the only trace it keeps, and it is never
// evicted: every merge ever replayed must stay resolvable. The user and tenant
// read models each hold one; a caller holds the model's lock.
type mergePointers map[id.StreamID]id.StreamID

// isRetired reports whether the stream was merged away.
func (p mergePointers) isRetired(aggID id.StreamID) bool {
	_, retired := p[aggID]
	return retired
}

// resolve follows the merge chain from a stream to the live survivor at its
// end; a stream that was not merged away answers with itself. Every pointer
// names the direct survivor of one merge, so a chain is at most as long as the
// pointer map: a walk that used every hop and is still on a merged stream
// found a cycle, where no stream is live, and answers with the zero ID.
func (p mergePointers) resolve(aggID id.StreamID) id.StreamID {
	for range len(p) + 1 {
		survivor, merged := p[aggID]
		if !merged {
			return aggID
		}
		aggID = survivor
	}
	return id.StreamID{}
}
