type Solution struct{}

func (s *Solution) Encode(strs []string) string {
	encoded_string := ""
	for i := 0; i < len(strs); i++ {
		encoded_string += strconv.Itoa(len(strs[i])) + "#" + strs[i]
	}
	return encoded_string
}

func (s *Solution) Decode(encoded string) []string {
	decoded_strs := make([]string, 0)
	i := 0
	for i < len(encoded) {
		j := i + strings.Index(encoded[i:], "#")
		length, err := strconv.Atoi(encoded[i:j])
		if err != nil {
			return nil
		}
		word := encoded[j+1:j+1+length]
		decoded_strs = append(decoded_strs, word)
		i = j + 1 + length
	}
	return decoded_strs
}
