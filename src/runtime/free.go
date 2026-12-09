package runtime

import (
	"internal/goarch"
	"internal/runtime/atomic"
	"unsafe"
)

// Free:

func Free(ptr uintptr) {
	s := spanOf(ptr)
	if s == nil {
		return
	}

	mp := getg().m.p.ptr()

	if s.isOwnedBy(mp.id) {
		// println("[Free] local")
		s.freeObject(ptr, true)
	} else if !s.isInCentral() {
		// println("[Free] foreign")
		targetP := allp[s.ownerP]
		_freeForeign(targetP, ptr)
	} else {
		s.freeObject(ptr, false)
		//println("[Free] central")
	}
}

func _freeForeign(pp *p, ptr uintptr) {
	// lock-free stack using object's first 8 bytes
	node := (*uintptr)(unsafe.Pointer(ptr))

	for {
		head := atomic.Loaduintptr(&pp.foreignFreeList)

		// next pointer
		*node = head

		if atomic.Casuintptr(&pp.foreignFreeList, head, ptr) {
			break
		}
	}
}

// FlushFree and FlushFreeLocal:

var flushFreeBusy uint32

// FlushFree
func FlushFree() {
	if !atomic.Cas(&flushFreeBusy, 0, 1) {
		return
	}

	_flushFree()

	atomic.Store(&flushFreeBusy, 0)
}

// FlushFreeLocal
//
//go:norace
func FlushFreeLocal() bool {
	return _flushFreeLocal(nil, false)
}

func flushFreeLocalOne(pp *p) {
	_flushFreeLocal(pp, false)
}

// flushFreeLocalFast
//
//go:norace
func flushFreeLocalFast() {
	_flushFreeLocal(nil, true)
}

// flushFreeLocal
//
//go:norace
func _flushFreeLocal(pp *p, deferCentral bool) bool {
	if pp == nil {
		pp = getg().m.p.ptr()
	}

	if pp == nil {
		return false
	}

	if pp.foreignFreeList == 0 {
		return false
	}

	head := atomic.Xchguintptr(&pp.foreignFreeList, 0)
	if head == 0 {
		return false
	}

	curr := head

	for curr != 0 {
		s := spanOf(curr)
		if s == nil {
			curr = *(*uintptr)(unsafe.Pointer(curr))
			continue
		}

		next := *(*uintptr)(unsafe.Pointer(curr))

		if s.isInCentral() {
			if deferCentral {
				// TODO: send to pp.centralFreeList
			} else {
				s.freeObject(curr, false)
			}
		} else if s.isOwnedBy(pp.id) {
			s.freeObject(curr, true)
		} else {
			pID := s.getOwnerP()
			if pID < gomaxprocs {
				_freeForeign(allp[pID], curr)
			} else { // P is dead, span is in mcentral
				if deferCentral {
					// TODO: send to pp.centralFreeList
				} else {
					s.freeObject(curr, false)
				}
			}
		}

		curr = next
	}

	if deferCentral {
		return true
	}

	return true

	// TODO: free pp.centralFreeList
}

// flushFreeOne
//
//go:norace
func flushFreeOne(pp *p, mp *p) {
	if pp == nil {
		// println("[flushFreeOne] pp == nil")
		return
	}

	if pp.foreignFreeList == 0 {
		// println("[flushFreeOne] foreignFreeList == 0")
		return
	}

	head := atomic.Xchguintptr(&pp.foreignFreeList, 0)
	if head == 0 {
		// println("[flushFreeOne] head == 0")
		return
	}

	// println("[flushFreeOne] I'm flushing one from foreignFreeList!")

	curr := head

	for curr != 0 {
		s := spanOf(curr)
		if s == nil {
			curr = *(*uintptr)(unsafe.Pointer(curr))
			continue
		}

		next := *(*uintptr)(unsafe.Pointer(curr))

		if mp != nil {
			if s.isOwnedBy(mp.id) { // span is ours
				s.freeObject(curr, true)
			} else {
				s.freeObject(curr, false)
			}
		} else {
			s.freeObject(curr, false) // no matter where the span is
		}

		curr = next
	}
}

// flushFree
//
//go:norace
func _flushFree() {
	mp := getg().m.p.ptr()

	println("_flushFree", mp, len(allp))

	for i := 0; i < len(allp); i++ {
		flushFreeOne(allp[i], mp)
	}
}

func GetP() {
	mp := getg().m.p.ptr()
	println("GetP", mp)
}

func RealUseStats() (inUseBytes uint64, inUseObjects uint64) {
	for i := int32(0); i < gomaxprocs; i++ {
		pp := allp[i]
		if pp == nil || pp.mcache == nil {
			continue
		}
		c := pp.mcache
		for j := 0; j < len(c.alloc); j++ {
			s := c.alloc[j]
			if s != nil && s.startAddr != 0 {
				inUseObjects += uint64(s.allocCount)
				inUseBytes += uint64(s.allocCount) * uint64(s.elemsize)
			}
		}
	}

	for i := 0; i < len(mheap_.central); i++ {
		cent := &mheap_.central[i].mcentral

		for listsIdx := 0; listsIdx < 4; listsIdx++ {
			var set *spanSet
			if listsIdx < 2 {
				set = &cent.partial[listsIdx] // partial unscavenged / scavenged
			} else {
				set = &cent.full[listsIdx-2] // full unscavenged / scavenged
			}

			spineLen := set.spineLen.Load()
			spineWrapper := set.spine.Load()
			spinePtr := spineWrapper.p
			if spinePtr == nil {
				continue
			}

			for blockIdx := uintptr(0); blockIdx < spineLen; blockIdx++ {
				blockSlicePtr := (*unsafe.Pointer)(unsafe.Pointer(uintptr(spinePtr) + blockIdx*goarch.PtrSize))
				blockPtr := atomic.Loadp(unsafe.Pointer(blockSlicePtr))
				if blockPtr == nil {
					continue
				}

				block := (*spanSetBlock)(blockPtr)
				for itemIdx := 0; itemIdx < spanSetBlockEntries; itemIdx++ {
					sptr := atomic.Loadp(unsafe.Pointer(&block.spans[itemIdx]))
					if sptr == nil {
						continue
					}

					s := (*mspan)(sptr)
					if s.startAddr != 0 {
						inUseObjects += uint64(s.allocCount)
						inUseBytes += uint64(s.allocCount) * uint64(s.elemsize)
					}
				}
			}
		}
	}

	return inUseBytes, inUseObjects
}
