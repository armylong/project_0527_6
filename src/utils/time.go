package utils

import (
	"fmt"
	"time"
)

func GetWeekNo(t time.Time) string {
	_, week := t.ISOWeek()
	return fmt.Sprintf("%d-W%02d", t.Year(), week)
}

func ParseWeekNo(weekNo string) (year, week int, err error) {
	_, err = fmt.Sscanf(weekNo, "%d-W%d", &year, &week)
	return
}

func GetWeekRange(weekNo string) (start, end time.Time, err error) {
	year, week, err := ParseWeekNo(weekNo)
	if err != nil {
		return
	}

	start = WeekStart(year, week)
	end = start.AddDate(0, 0, 7)
	return
}

func WeekStart(year, week int) time.Time {
	jan4 := time.Date(year, 1, 4, 0, 0, 0, 0, time.UTC)
	weekday := int(jan4.Weekday())
	if weekday == 0 {
		weekday = 7
	}
	week1Start := jan4.AddDate(0, 0, -weekday+1)
	return week1Start.AddDate(0, 0, (week-1)*7)
}

func GetCurrentWeekNo() string {
	return GetWeekNo(time.Now())
}

func GetNextWeekNo() string {
	return GetWeekNo(time.Now().AddDate(0, 0, 7))
}

func GetPreviousWeekNo() string {
	return GetWeekNo(time.Now().AddDate(0, 0, -7))
}
