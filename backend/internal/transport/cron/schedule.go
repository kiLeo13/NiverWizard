package cron

import "fmt"

// Schedule holds a wall-clock crontab expression (5-field standard or
// 6-field with leading seconds).
type Schedule struct {
	expr        string
	withSeconds bool
}

func (s Schedule) String() string {
	return s.expr
}

// Cron parses a standard 5-field expression: minute hour dom month dow.
func Cron(expr string) *Schedule {
	return &Schedule{expr: expr}
}

// CronWithSeconds parses a 6-field expression: second minute hour dom month dow.
func CronWithSeconds(expr string) *Schedule {
	return &Schedule{expr: expr, withSeconds: true}
}

// EveryMinute maps to "* * * * *" (top of every minute at :00).
func EveryMinute() *Schedule {
	return Cron("* * * * *")
}

// EveryNMinutes maps to "*/n * * * *". Out-of-range values fail at Register.
func EveryNMinutes(n int) *Schedule {
	return Cron(fmt.Sprintf("*/%d * * * *", n))
}

// EveryHour maps to "0 * * * *" (top of every hour at :00:00).
func EveryHour() *Schedule {
	return Cron("0 * * * *")
}

// EveryNHours maps to "0 */n * * *". Out-of-range values fail at Register.
func EveryNHours(n int) *Schedule {
	return Cron(fmt.Sprintf("0 */%d * * *", n))
}

// EveryDayAt runs daily at the given 24-hour clock time (minute hour * * *).
func EveryDayAt(hour, minute int) *Schedule {
	return Cron(fmt.Sprintf("%d %d * * *", minute, hour))
}
