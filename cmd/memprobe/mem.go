package main

import "runtime"

// heapLive 返回一次强制 GC 后的存活堆字节数。
func heapLive() int {
	runtime.GC()
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	return int(ms.HeapAlloc)
}
