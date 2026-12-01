package sqlite

const (
	languageCodeEn = "en"
	languageCodeRu = "ru"

	languageIDEn = 2
	languageIDRu = 1
)

func languageID(code string) (int, bool) {
	switch code {
	case languageCodeEn:
		return languageIDEn, true
	case languageCodeRu:
		return languageIDRu, true
	default:
		return 0, false
	}
}
