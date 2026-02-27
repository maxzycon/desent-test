package timeutil

import (
	"fmt"
	"strconv"
	"time"

	"github.com/sirupsen/logrus"
)

func FromString(str string) (time.Time, error) {
	return time.Parse("2006-01-02 15:04:05", str)
}

func FromStringDateOnly(str string) (time.Time, error) {
	return time.Parse("2006-01-02", str)
}

func ToString(date time.Time) string {
	return date.Format("2006-01-02 15:04:05")
}

func ToTimestamp(date time.Time) int64 {
	return date.Unix()
}

func ToStringDateOnly(date time.Time) string {
	return date.Format("2006-01-02")
}

func ToStringDateOnlyReverse(date *time.Time) string {
	if date == nil {
		return "-"
	}
	return date.Format("02-01-2006")
}

func DateTimeFromString(str string) (time.Time, error) {
	return time.Parse("2006-01-02T15:04:05Z", str)
}

func DateTimeFromStringRFC3339(str string) (time.Time, error) {
	return time.Parse(time.RFC3339, str)
}

func StringUnixToTime(str string) (time.Time, error) {
	end, err := strconv.ParseInt(str, 10, 64)

	if err != nil {
		logrus.Errorf("error parse int timeUtil %v", err)
	}

	return time.Unix(end, 0), nil
}

func ConvertLocalTime(t time.Time) (local time.Time) {
	loc, _ := time.LoadLocation("Asia/Jakarta")
	return t.In(loc)
}

func RangeDate(start, end time.Time) func() time.Time {
	y, m, d := start.Date()
	start = time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
	y, m, d = end.Date()
	end = time.Date(y, m, d, 0, 0, 0, 0, time.UTC)

	return func() time.Time {
		if start.After(end) {
			return time.Time{}
		}
		date := start
		start = start.AddDate(0, 0, 1)
		return date
	}
}

func CheckCutoffDate(cutoffTime string) (string, error) {
	currentTime := ConvertLocalTime(time.Now())

	// Parse cutoff time string (HH:MM format)
	cutoff, err := time.Parse("15:04", cutoffTime)
	if err != nil {
		return "", fmt.Errorf("invalid cutoff time format: %v", err)
	}

	// Create cutoff time for today
	cutoffToday := time.Date(
		currentTime.Year(),
		currentTime.Month(),
		currentTime.Day(),
		cutoff.Hour(),
		cutoff.Minute(),
		0, 0,
		currentTime.Location(),
	)

	var targetDate time.Time

	// Check if current time is past or equal to cutoff
	if currentTime.Equal(cutoffToday) || currentTime.After(cutoffToday) {
		// If past cutoff, use next day
		targetDate = currentTime.AddDate(0, 0, 1)
		fmt.Printf("Time is past %s cutoff\n", cutoffTime)
	} else {
		// If before cutoff, use today
		targetDate = currentTime
		fmt.Printf("Time is before %s cutoff\n", cutoffTime)
	}

	// Return date as string in YYYY-MM-DD format
	return targetDate.Format("2006-01-02"), nil
}

func StartDateTimestamp(startDate string) (string, error) {
	currentTime := ConvertLocalTime(time.Now())

	// Parse cutoff time string (HH:MM format)
	parsedStartDate, err := time.Parse("2006-01-02", startDate)
	if err != nil {
		return "", fmt.Errorf("invalid start date format: %w", err)
	}

	// Create cutoff time for today
	result := time.Date(
		parsedStartDate.Year(),
		parsedStartDate.Month(),
		parsedStartDate.Day(),
		0,
		0,
		0,
		0,
		currentTime.Location(),
	)
	// Return date as string in YYYY-MM-DD HH:MM:SS format
	return result.Format("2006-01-02 15:04:05"), nil
}

func EndDateTimestamp(startDate string) (string, error) {
	currentTime := ConvertLocalTime(time.Now())

	// Parse cutoff time string (HH:MM format)
	parsedStartDate, err := time.Parse("2006-01-02", startDate)
	if err != nil {
		return "", fmt.Errorf("invalid start date format: %w", err)
	}

	// Create cutoff time for today
	result := time.Date(
		parsedStartDate.Year(),
		parsedStartDate.Month(),
		parsedStartDate.Day(),
		23,
		59,
		59,
		0,
		currentTime.Location(),
	)
	// Return date as string in YYYY-MM-DD HH:MM:SS format
	return result.Format("2006-01-02 15:04:05"), nil
}
