//go:build !amd64

package atomic

func Xadd16(ptr *uint16, delta int16) uint16 {
	panic("Xadd16 not implemented on this architecture")
}
