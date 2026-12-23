//go:build !amd64 && !arm64 && !ppc64le && !s390x && !riscv64

package tools

// 禁止编译到32位平台；请使用64位架构
// Compilation for 32-bit platforms is prohibited; please use a 64-bit architecture.

type Err32BitPlatformNotSupported_Use64BitArch int

var _ = Err32BitPlatformNotSupported_Use64BitArch(1 << 40)
