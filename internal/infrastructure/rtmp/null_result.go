// Explicit sentinel letting selected RPC handlers emit an AMF0 null _result without changing ordinary nil behavior.
package rtmp

type nullResultSentinel struct{}

var NullResult interface{} = nullResultSentinel{}

func IsNullResult(v interface{}) bool {
	if v == nil {
		return false
	}
	_, ok := v.(nullResultSentinel)
	return ok
}
