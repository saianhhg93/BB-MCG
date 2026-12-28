// Feature gates for closed instance modes (Trials, Nine Floor, Dota, and the tower reset).
package instance

const FeatureNotOpenMessage = "Tính năng này chưa mở."

func TrialsOpen() bool {
	return true
}

func NineFloorOpen() bool {
	return true
}

func DotaOpen() bool {
	return false
}

func HMTResetOpen() bool {
	return true
}
