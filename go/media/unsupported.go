//go:build !cgo || (!android && !darwin)

package media

func askMicrophone(uint64) bool   { return false }
func setCamera(uint64, bool) bool { return false }
