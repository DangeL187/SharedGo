package main

import (
	"fmt"
	"runtime"
	"runtime/debug"
	"sync"
	"unsafe"
)

func SafeUintSub(a, b uint64) int64 {
	if a >= b {
		return int64(a - b)
	}
	return -int64(b - a)
}

func printHeapObjects() {
	a, b := runtime.RealUseStats()
	fmt.Printf("totalMem %f KB, totalObjects %d\n", float64(a)/1024, b)
}

//go:linkname spanOf runtime.spanOf
func spanOf(p uintptr) unsafe.Pointer

////go:linkname Free runtime.Free
//func Free(ptr uintptr)

///go:linkname RealUseStats runtime.RealUseStats
//func RealUseStats() (inUseBytes uint64, inUseObjects uint64)

type Obj struct {
	Data [64]byte
}

const (
	N                   = 10000
	TestForeignFree     = true
	ForeignWorkers      = 2
	PressureAllocations = 1000
	LogInterval         = 200
)

var BlackHole *Obj

var objs []*Obj
var Sink any

func allocObj() *Obj {
	o := new(Obj)
	Sink = o
	return o
}

func main() {
	//runtime.GOMAXPROCS(1)
	debug.SetGCPercent(-1)
	fmt.Println("=== STRESS TEST ===")

	mem0, obj0 := runtime.RealUseStats()
	printHeapObjects()

	objs = make([]*Obj, N)
	for i := range objs {
		objs[i] = allocObj()
		//ptr := uintptr(unsafe.Pointer(objs[i]))
		//fmt.Println("create", ptr, spanOf(ptr))
		//runtime.Free(ptr)
	}

	mem1, obj1 := runtime.RealUseStats()
	printHeapObjects()
	fmt.Printf("(less is better) delta_mem: %f KB, delta_obj %d\n", float64(SafeUintSub(mem1, mem0))/1024, SafeUintSub(obj1, obj0))

	//free(objs)
	//runtime.FlushFree()
	//runtime.GC()
	//runtime.GC()
	fmt.Println("free done.")

	mem2, obj2 := runtime.RealUseStats()
	printHeapObjects()
	fmt.Printf("(less is better) delta_mem: %f KB, delta_obj %d\n", float64(SafeUintSub(mem2, mem1))/1024, SafeUintSub(obj2, obj1))

	runtime.FlushFree()

	mem3, obj3 := runtime.RealUseStats()
	printHeapObjects()
	fmt.Printf("(less is better) delta_mem: %f KB, delta_obj %d\n", float64(SafeUintSub(mem3, mem2))/1024, SafeUintSub(obj3, obj2))

	if TestForeignFree {
		foreignFreeStorm(objs)
		fmt.Println("Foreign free done.")
	}

	//runtime.FlushFree()

	mem4, obj4 := runtime.RealUseStats()
	printHeapObjects()
	fmt.Printf("(less is better) delta_mem: %f KB, delta_obj %d\n", float64(SafeUintSub(mem4, mem3))/1024, SafeUintSub(obj4, obj3))

	return

	//runtime.FlushFreeLocal()

	// ----------------------------------------------------
	// PHASE: PRESSURE WITH LIVE MONITORING
	// ----------------------------------------------------
	fmt.Println("--- MONITORING ---")

	for i := 1; i <= PressureAllocations; i++ {

		//if BlackHole != nil {
		//	runtime.Free(uintptr(unsafe.Pointer(BlackHole)))
		//}

		o := new(Obj)

		BlackHole = o

		if i%LogInterval == 0 {
			printHeapObjects()
		}
	}

	//runtime.Free(uintptr(unsafe.Pointer(BlackHole)))
	BlackHole = nil
	//runtime.FlushFree()

	fmt.Println("----------------------------------------")

	//memAfter := m.HeapAlloc
	//deltaMem := int64(memAfter) - int64(memBefore)

	fmt.Printf("\n[END] Results:\n")
	//fmt.Printf("Memory BEFORE:    %d KB\n", memBefore/1024)
	//fmt.Printf("Memory AFTER: %d KB\n", memAfter/1024)
	//fmt.Printf("Delta: %d KB\n", deltaMem/1024)

	//expectedGrowth := int64(PressureAllocations * 64)

	//if deltaMem < expectedGrowth/2 {
	//	fmt.Printf("\nResult: PASS. Delta (%d KB) is less than expected %d KB.\n", deltaMem/1024, expectedGrowth/1024)
	//} else {
	//	fmt.Printf("\nResult: FAIL. Heap grew on %d KB.\n", deltaMem/1024)
	//}
}

func free(objs []*Obj) {
	for i := 0; i < N; i++ {
		p := uintptr(unsafe.Pointer(objs[i]))
		runtime.Free(p)
		//fmt.Println("delete", p, spanOf(p))
		objs[i] = nil
	}
}

func foreignFreeStorm(objs []*Obj) {
	var wg sync.WaitGroup
	for w := 0; w < ForeignWorkers; w++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := N / 10; i < N; i++ {
				if i%ForeignWorkers != id {
					continue
				}
				if objs[i] == nil {
					continue
				}
				p := uintptr(unsafe.Pointer(objs[i]))
				runtime.Free(p)
				objs[i] = nil
			}
		}(w)
	}
	wg.Wait()
}
