package socialinteractions

import "strings"

var irregularVerbs = map[string]string{
	"be": "was", "become": "became", "begin": "began", "break": "broke", "bring": "brought",
	"buy": "bought", "choose": "chose", "come": "came", "do": "did", "drink": "drank",
	"eat": "ate", "fall": "fell", "find": "found", "fly": "flew", "forget": "forgot",
	"get": "got", "give": "gave", "go": "went", "have": "had", "hear": "heard",
	"know": "knew", "make": "made", "meet": "met", "run": "ran", "say": "said",
	"see": "saw", "sell": "sold", "send": "sent", "sing": "sang", "sit": "sat",
	"speak": "spoke", "stand": "stood", "take": "took", "teach": "taught", "tell": "told",
	"think": "thought", "write": "wrote",
}

// PastTense returns the past tense of an English verb, as the PHP package's
// Helpers::convertToPastTense forms it.
func PastTense(word string) string {
	if past, ok := irregularVerbs[word]; ok {
		return past
	}

	if word == "" {
		return "ed"
	}

	last := word[len(word)-1:]

	switch {
	case last == "e":
		return word + "d"
	case strings.Contains("aioulrn", last):
		return word + last + "ed"
	default:
		return word + "ed"
	}
}
