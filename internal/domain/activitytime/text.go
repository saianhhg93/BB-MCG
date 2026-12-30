// Texts are written with the original times. Text moves the times and the weekday in them to the schedule in force. Times outside the
// activity, such as the sign-up days of a guild war, stay as they are.
package activitytime

import (
	"fmt"
	"regexp"
	"strings"
	"time"
)

var (
	clockPattern = regexp.MustCompile(`\b([01]\d|2[0-3]):([0-5]\d)\b`)
	dayNames     = [8]string{"", "thứ hai", "thứ ba", "thứ tư", "thứ năm", "thứ sáu", "thứ bảy", "chủ nhật"}
)

func Text(key, text string) string {
	spec, p := table[key], planFor(key)
	if p.start != spec.Start {
		text = clockPattern.ReplaceAllStringFunc(text, func(found string) string {
			clock, _ := time.Parse("15:04", found)
			at := time.Duration(clock.Hour())*time.Hour + time.Duration(clock.Minute())*time.Minute
			if at < spec.Start || at > spec.Start+spec.Span {
				return found
			}
			at += p.start - spec.Start
			return fmt.Sprintf("%02d:%02d", int(at.Hours()), int(at.Minutes())%60)
		})
	}
	if p.day != spec.Day {
		text = strings.ReplaceAll(text, dayNames[spec.Day], dayNames[p.day])
	}
	return text
}
