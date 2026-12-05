package main

import (
	"math/rand"
)

func RandomInt(min, max int) int {
	return rand.Intn(max-min+1) + min
}

func RandomDigit() string{
	return string(rune(RandomInt(48, 57)))
}

func RandomUppercase() string{
	return string(rune(RandomInt(65, 90)))
}

func RandomLowercase() string{
	return string(rune(RandomInt(97, 122)))
}

func PwdGen(chars int, digits bool, uppercase bool, lowercase bool, symbols bool) string {
	var result string

	for i := 1; i <= chars; i++ {
		arr := []string{}
		if digits {
			arr = append(arr,RandomDigit())
		}
		if uppercase {
			arr = append(arr,RandomUppercase())
		}
		if lowercase {
			arr = append(arr,RandomLowercase())
		}
		if symbols {
			arr = append(arr,"!")
			arr = append(arr,"@")
			arr = append(arr,"#")
			arr = append(arr,"$")
		}
		result += arr[rand.Intn(len(arr))]
	}
	return result
}