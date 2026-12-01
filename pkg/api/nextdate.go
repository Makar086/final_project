package api

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const dateFormat = "20060102"

func afterNow(date, now time.Time) bool {
	y1, m1, d1 := date.Date()
	y2, m2, d2 := now.Date()
	if y1 != y2 {
		return y1 > y2
	}
	if m1 != m2 {
		return m1 > m2
	}
	return d1 > d2
}

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	if repeat == "" {
		return "", errors.New("не указано правило повторения")
	}

	date, err := time.Parse(dateFormat, dstart)
	if err != nil {
		return "", fmt.Errorf("некорректная исходная дата: %w", err)
	}

	parts := strings.Split(repeat, " ")
	switch parts[0] {
	case "d":
		if len(parts) != 2 {
			return "", errors.New("некорректный формат правила d")
		}
		interval, err := strconv.Atoi(parts[1])
		if err != nil {
			return "", errors.New("некорректное число дней в правиле d")
		}
		if interval <= 0 || interval > 400 {
			return "", errors.New("интервал дней должен быть от 1 до 400")
		}

		for {
			date = date.AddDate(0, 0, interval)
			if afterNow(date, now) {
				break
			}
		}
		return date.Format(dateFormat), nil

	case "y":
		if len(parts) != 1 {
			return "", errors.New("некорректный формат правила y")
		}
		for {
			date = date.AddDate(1, 0, 0)
			if afterNow(date, now) {
				break
			}
		}
		return date.Format(dateFormat), nil

	case "w":
		if len(parts) != 2 {
			return "", errors.New("некорректный формат правила w")
		}
		var allowedWeekdays [8]bool // 1 (Пн) .. 7 (Вс)
		for _, dayStr := range strings.Split(parts[1], ",") {
			day, err := strconv.Atoi(dayStr)
			if err != nil || day < 1 || day > 7 {
				return "", errors.New("некорректный день недели в правиле w")
			}
			allowedWeekdays[day] = true
		}

		for {
			date = date.AddDate(0, 0, 1)
			if !afterNow(date, now) {
				continue
			}
			wd := int(date.Weekday())
			if wd == 0 {
				wd = 7
			}
			if allowedWeekdays[wd] {
				return date.Format(dateFormat), nil
			}
		}

	case "m":
		if len(parts) < 2 || len(parts) > 3 {
			return "", errors.New("некорректный формат правила m")
		}

		var allowedDays [32]bool // 1..31
		var lastDay, prevLastDay bool

		for _, dayStr := range strings.Split(parts[1], ",") {
			day, err := strconv.Atoi(dayStr)
			if err != nil {
				return "", errors.New("некорректный день месяца в правиле m")
			}
			switch {
			case day >= 1 && day <= 31:
				allowedDays[day] = true
			case day == -1:
				lastDay = true
			case day == -2:
				prevLastDay = true
			default:
				return "", errors.New("день месяца вне допустимого диапазона")
			}
		}

		var allowedMonths [13]bool // 1..12
		if len(parts) == 3 {
			for _, mStr := range strings.Split(parts[2], ",") {
				m, err := strconv.Atoi(mStr)
				if err != nil || m < 1 || m > 12 {
					return "", errors.New("некорректный месяц в правиле m")
				}
				allowedMonths[m] = true
			}
		} else {
			for i := 1; i <= 12; i++ {
				allowedMonths[i] = true
			}
		}

		for {
			date = date.AddDate(0, 0, 1)
			if !afterNow(date, now) {
				continue
			}
			month := int(date.Month())
			if !allowedMonths[month] {
				continue
			}

			day := date.Day()
			daysInMonth := time.Date(date.Year(), date.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()

			if allowedDays[day] || (lastDay && day == daysInMonth) || (prevLastDay && day == daysInMonth-1) {
				return date.Format(dateFormat), nil
			}
		}

	default:
		return "", errors.New("неподдерживаемый формат правила повторения")
	}
}

func nextDayHandler(w http.ResponseWriter, r *http.Request) {
	nowStr := r.FormValue("now")
	dateStr := r.FormValue("date")
	repeat := r.FormValue("repeat")

	var now time.Time
	var err error

	if nowStr == "" {
		now = time.Now()
	} else {
		now, err = time.Parse(dateFormat, nowStr)
		if err != nil {
			http.Error(w, "некорректный параметр now", http.StatusBadRequest)
			return
		}
	}

	next, err := NextDate(now, dateStr, repeat)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte(next))
}