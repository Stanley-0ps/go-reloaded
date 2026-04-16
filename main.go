package main

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Println("Invalid number of arguments.")
		return
	}

	inputFile := os.Args[1]
	outputFile := os.Args[2]

	data, err := os.ReadFile(inputFile)
	if err != nil {
		fmt.Println("Error reading input file")
		return
	}
	fmt.Println("input file read successfully.")
	text := string(data)

	text = transformation(text)
	text = fixArticle(text)
	text = fixPunc(text)
	text = fixQuotes(text)

	err = os.WriteFile(outputFile, []byte(text), 0644)
	if err != nil {
		fmt.Println("Error writing output file")
		return
	}

	fmt.Println("output file written successfully.")

}

func capitlize(text string) string {
	result := strings.ToUpper(text[0:1]) + strings.ToLower(text[1:])
	return result
}

func transformation(text string) string {
	tokens := strings.Fields(text)
	var result []string

	for i := 0; i < len(tokens); i++ {
		token := tokens[i]
		if token == "(cap)" && len(result) > 0 {
			result[len(result)-1] = capitlize(result[len(result)-1])
			continue
		}
		if token == "(up)" && len(result) > 0 {
			result[len(result)-1] = strings.ToUpper(result[len(result)-1])
			continue
		}
		if token == "(low)" && len(result) > 0 {
			result[len(result)-1] = strings.ToLower(result[len(result)-1])
			continue
		}
		if token == "(hex)" && len(result) > 0 {
			val := result[len(result)-1]
			num, _ := strconv.ParseInt(val, 16, 64)
			result[len(result)-1] = strconv.FormatInt(num, 10)
		}
		if token == "(bin)" && len(result) > 0 {
			val := result[len(result)-1]
			num, _ := strconv.ParseInt(val, 2, 64)
			result[len(result)-1] = strconv.FormatInt(num, 10)
		}
		if token == "(cap," && i+1 < len(tokens) {
			numToken := strings.TrimSuffix(tokens[i+1], ")")
			n, err := strconv.Atoi(numToken)

			if err == nil {
				for i := 0; i < n && i < len(result); i++ {
					result[len(result)-1-i] = capitlize(result[len(result)-1-i])
				}
			}
			i++
			continue
		}
		if token == "(up," && i+1 < len(tokens) {
			numToken := strings.TrimSuffix(tokens[i+1], ")")
			n, err := strconv.Atoi(numToken)

			if err == nil {
				for i := 0; i < n && i < len(result); i++ {
					result[len(result)-1-i] = strings.ToUpper(result[len(result)-1-i])
				}
			}
			i++
			continue
		}
		if token == "(low," && i+1 < len(tokens) {
			numToken := strings.TrimSuffix(tokens[i+1], ")")
			n, err := strconv.Atoi(numToken)

			if err == nil {
				for i := 0; i < n && i < len(result); i++ {
					result[len(result)-1-i] = strings.ToLower(result[len(result)-1-i])
				}
			}
			i++
			continue
		}
		result = append(result, token)
	}
	return strings.Join(result, " ")
}

func fixArticle(text string) string {
	words := strings.Fields(text)

	for i := 0; i < len(words)-1; i++ {
		if words[i] == "a" && strings.Contains("aeiouh", strings.ToLower(string(words[i+1][0]))) {
			words[i] = "an"
		}
	}
	return strings.Join(words, " ")
}

func fixPunc(text string) string {
	// Trim outer spaces
	text = strings.TrimSpace(text)

	// Collapse multiple spaces
	spaceRegex := regexp.MustCompile(`\s+`)
	text = spaceRegex.ReplaceAllString(text, " ")

	// Remove space before punctuation
	beforePunc := regexp.MustCompile(`\s+([,.:;?!])`)
	text = beforePunc.ReplaceAllString(text, "$1")

	// Ensure space after punctuation
	afterPunc := regexp.MustCompile(`([,.:;?!])([^\s])`)
	text = afterPunc.ReplaceAllString(text, "$1 $2")

	return text
}

// Handles quotes cleanly
func fixQuotes(text string) string {
	// Remove space after opening quote
	openQuote := regexp.MustCompile(`'\s+`)
	text = openQuote.ReplaceAllString(text, "'")

	// Remove space before closing quote
	closeQuote := regexp.MustCompile(`\s+'`)
	text = closeQuote.ReplaceAllString(text, "'")

	return text
}
