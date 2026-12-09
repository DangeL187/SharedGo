package runtime

//go:noescape
func Load16(ptr *uint16) uint16

//go:noescape
func Loadint16(ptr *int16) int16

//go:noescape
func Xadd16(ptr *uint16, delta int16) uint16

//go:noescape
func Store16(ptr *uint16, val uint16)
