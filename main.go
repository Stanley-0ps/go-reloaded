package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func WriteToFile(input string) {
	inputText := fmt.Sprint(input)
	os.WriteFile("sample.txt", []byte(inputText), 0644)
}

func main() {
	fmt.Println(HexToDecimal("1E"))
	fmt.Println(BinToDecimal("10"))
	fmt.Println(ToCap("bridge"))
	fmt.Println(ToLow("SHOUTING"))
	fmt.Println(ToUp("go"))
	fmt.Println(LastWordsToUp([]string{"This", "is", "so", "exciting"}, 2))
	fmt.Println(LastWordsToLow([]string{"This", "is", "SO", "EXCITING"}, 2))
	fmt.Println(LastWordsToCap([]string{"This", "is", "so", "exciting"}, 2))
	fmt.Println(FixPuncWithSpace([]string{"I", "was", "sitting", "over", "there", ",", "and", "then", "BAMM", "!!"}))
}

func HexToDecimal(hex string) int64 {
	result, _ := strconv.ParseInt(hex, 16, 64)
	return result
}
func BinToDecimal(bin string) int64 {
	result, _ := strconv.ParseInt(bin, 2, 64)
	return result
}
func ToCap(word string) string {
	result := strings.ToUpper(word[0:1]) + strings.ToLower(word[1:])
	return result
}
func ToLow(word string) string {
	result := strings.ToLower(word)
	return result
}
func ToUp(word string) string {
	result := strings.ToUpper(word)
	return result
}
func LastWordsToUp(words []string, num int) []string {
	for i := len(words) - num; i < len(words); i++ {
		words[i] = strings.ToUpper(words[i])
	}
	return words
}
func LastWordsToLow(words []string, num int) []string {
	for i := len(words) - num; i < len(words); i++ {
		words[i] = strings.ToLower(words[i])
	}
	return words
}
func LastWordsToCap(words []string, num int) []string {
	for i := len(words) - num; i < len(words); i++ {
		words[i] = ToCap(words[i])
	}
	return words
}
func FixPuncWithSpace(word []string) string {
	result := ""

	for i, t := range word {
		if i > 0 && !strings.ContainsAny(t, ".,!?:;") {
			result += " "
		}
		result += t
	}
	return result
}
