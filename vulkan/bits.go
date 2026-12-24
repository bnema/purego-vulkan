package vulkan

// PackBits24_8 builds the word of a C bitfield pair of 24 and 8 bits, such as
// AccelerationStructureInstanceKHR.InstanceCustomIndexAndMask. The low 24 bits
// hold low24 and the top 8 bits hold high8; higher bits of either are dropped.
func PackBits24_8(low24, high8 uint32) uint32 {
	return low24&0x00FFFFFF | high8<<24
}
