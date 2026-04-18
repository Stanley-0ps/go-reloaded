# 📝 Text Formatter CLI (Go)

This project is a command-line text processing tool written in Go. It reads text from an input file, applies a series of transformations and formatting rules, and writes the cleaned and modified result to an output file.

## 🚀 Features

The program performs multiple text transformations, including:

### 🔤 Case Transformations

Supports inline commands within the text:

* `(cap)` → Capitalizes the previous word
* `(up)` → Converts the previous word to uppercase
* `(low)` → Converts the previous word to lowercase

It also supports applying transformations to multiple previous words:

* `(cap, N)` → Capitalizes the last N words
* `(up, N)` → Uppercases the last N words
* `(low, N)` → Lowercases the last N words

### 🔢 Number Conversion

* `(hex)` → Converts the previous word from hexadecimal to decimal
* `(bin)` → Converts the previous word from binary to decimal

### ✍️ Grammar Fixes

* Automatically converts `"a"` to `"an"` when followed by a vowel or “h”

### 🧹 Punctuation Cleanup

* Removes unnecessary spaces around punctuation
* Ensures proper punctuation placement

### 💬 Quote Formatting

* Trims extra spaces inside:

  * Single quotes `'like this'`
  * Double quotes `"like this"`

## 📂 Usage

Run the program with:

```bash
go run . input.txt output.txt
```

### Arguments:

* `input.txt` → File containing the raw text
* `output.txt` → File where the processed text will be saved

## 📌 Example

### Input:

```
hello world (cap)
this is a apple
ff (hex)
101 (bin)
" hello   world "
```

### Output:

```
hello World
this is an apple
255
5
"hello world"
```

## ⚠️ Notes

* The program expects exactly two arguments (input and output file paths)
* Invalid or missing arguments will result in an error message
* Input is processed line by line for consistency

## 🛠️ Tech Stack

* Go (Golang)
* Standard library only (`fmt`, `os`, `strings`, `strconv`)

---
