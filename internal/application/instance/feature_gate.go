// Feature gates for closed instance modes (Trials, Nine Floor, and the tower reset).
package instance

const FeatureNotOpenMessage = "Tính năng này chưa mở."

func TrialsOpen() bool {
	return true
}

func NineFloorOpen() bool {
	return true
}

func HMTResetOpen() bool {
	return true
}
