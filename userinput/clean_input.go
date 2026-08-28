package userinput

func CleanInput(text string) []string {
	words := []string{}
	word := ""
	for i := 0; i < len(text); i++ {
		if text[i] != ' ' {
			word += string(text[i])
		} else {
			if word != "" {
				words = append(words, word)
			}
			word = ""
		}
	}
	if text[len(text)-1] != ' ' {
		words = append(words, word)
	}
	return words
}
