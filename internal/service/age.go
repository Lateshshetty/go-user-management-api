package service

import "time"

func CalculateAge(dob time.Time, today time.Time) int {
	age := today.Year() - dob.Year()

	birthdayThisYear := time.Date(today.Year(), dob.Month(), dob.Day(), 0, 0, 0, 0, today.Location())
	if today.Before(birthdayThisYear) {
		age--
	}

	return age
}
