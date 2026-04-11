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
func ReadFromFile(){
	os.ReadFile()
}

func main() {

	inputFile := os.Args[1]
	outputFile := os.Args[2]

	WriteToFile(inputFile)

	/*fmt.Println("Input: ", inputFile)
	fmt.Println("Output: ", outputFile)*/



	fmt.Println(HexToDecimal("1E"))
	fmt.Println(BinToDecimal("10"))
	fmt.Println(ToCap("bridge"))
	fmt.Println(ToLow("SHOUTING"))
	fmt.Println(ToUp("go"))
	fmt.Println(LastWordsToUp([]string{"This", "is", "so", "exciting"}, 2))
	fmt.Println(LastWordsToLow([]string{"This", "is", "SO", "EXCITING"}, 2))
	fmt.Println(LastWordsToCap([]string{"This", "is", "so", "exciting"}, 2))
	fmt.Println(FixPuncWithSpace([]string{"I", "was", "sitting", "over", "there", ",", "and", "then", "BAMM", "!!"}))
	fmt.Println(FixPuncWithSpace([]string{"I", "was", "thinking", ".", ".", ".", "You", "were", "right"}))
	fmt.Println(FixSingleQuote("'I am the most well-known homosexual in the world'"))
	fmt.Println(FixArticle("There it was. A amazing rock!"))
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
func FixSingleQuote(word string) string {
	word = strings.Trim(word, "'")
	word = strings.TrimSpace(word)
	return "'" + word + "'"
}
func FixArticle(word string) string {
	words := strings.Fields(word)

	for i := 0; i < len(words)-1; i++ {
		if words[i] == "a" && strings.Contains("aeiouh", strings.ToLower(string(words[i+1][0]))) {
			words[i] = "an"
		}
		if words[i] == "A" && strings.Contains("aeiouh", strings.ToLower(string(words[i+1][0]))) {
			words[i] = "An"
		}
	}
	return strings.Join(words, " ")
}

func Transformation(text string) {
	tokens := strings.Fields(text)
	var num int
	var result []string

	for i := 0; i < len(tokens); i++ {
		token := tokens[i]

		if token == "(hex)" && len(result) > 0 {
			HexToDecimal(text)
			continue
		}
		if token == "(bin)" && len(result) > 0 {
			BinToDecimal(text)
			continue
		}
		if token == "(up)" && len(result) > 0 {
			ToUp(text)
			continue
		}
		if token == "(low)" && len(result) > 0 {
			ToLow(text)
			continue
		}
		if token == "(cap)" && len(result) > 0 {
			ToCap(text)
			continue
		}
		if token == "(up," && i+1 < len(tokens) {
			LastWordsToUp([]string{text}, num)
			continue
		}
		if token == "(low," && i+1 < len(tokens) {
			LastWordsToLow([]string{text}, num)
			continue
		}
		if token == "(cap," && i+1 < len(tokens) {
			LastWordsToCap([]string{text}, num)
		}
	}

}
