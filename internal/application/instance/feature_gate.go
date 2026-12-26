// Feature gates for closed instance modes (Trials, Nine Floor, Dota, and HMT reset).
package instance

const FeatureNotOpenMessage = "Tính năng này chưa mở."

func TrialsOpen() bool {
	return false
}

func NineFloorOpen() bool {
	return false
}

func DotaOpen() bool {
	return false
}

func HMTResetOpen() bool {
	return false
}
