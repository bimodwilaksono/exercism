package raindrops


import (
    "strconv"
)

func IsDivThree(number int) bool {
    return number % 3 == 0
}

func IsDivFive(number int) bool {
    return number % 5 == 0
}

func IsDivSeven(number int) bool {
    return number % 7 == 0
}
func Convert(number int) string {
	if (IsDivThree(number) && IsDivFive(number) && IsDivSeven(number)) {
        return "PlingPlangPlong"
    }

    if (IsDivThree(number) && IsDivFive(number)) {
        return "PlingPlang"
    }

    if (IsDivThree(number) && IsDivSeven(number)) {
        return "PlingPlong"
    }

    if (IsDivSeven(number) && IsDivFive(number)) {
        return "PlangPlong"
    }

    if (IsDivThree(number)) {
        return "Pling"
    }

    if (IsDivFive(number)) {
        return "Plang"
    }

    if (IsDivSeven(number)) {
        return "Plong"
    }

    return strconv.Itoa(number)
}
