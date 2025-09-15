package conditional

func Grade(score int) string {
	switch {
	case score > 0 && score <= 50:
		return "2"
	case score > 50 && score <= 70:
		return "3"
	case score > 70 && score <= 90:
		return "4"
	case score > 90 && score <= 100:
		return "5"
	default:
		return "error"
	}
}

func Old(age int) string {
	if age > 0 && age < 18 {
		return "Underage"
	} else if age >= 18 && age <= 200 {
		return "OK"
	} else {
		return "WTF"
	}
}
