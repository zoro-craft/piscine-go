package piscine

func Rot14(s string) string {
  alphabet1 := []rune{}
  alphabet2 := []rune{}
  // populate lowercase alphabet
  for i := 'a'; i <= 'z'; i++ {
    alphabet1 = append(alphabet1, i)
  }
  // populate uppercase alphabet
  for i := 'A'; i <= 'Z'; i++ {
    alphabet2 = append(alphabet2, i)
  }
  // newStr
  newStr := ""
  // loop over the string in parameter
  for _, char := range s {
    if char >= 'a' && char <= 'z' {
      // calculate position
      actualPosition := int(char - 'a')
      newPosition := actualPosition + 14
      if newPosition < len(alphabet1) {
        newStr += string(alphabet1[newPosition])
      } else {
        // calculate offset (how far past the end)
        offset := newPosition - len(alphabet1)
        newStr += string(alphabet1[offset])
      }
    } else if char >= 'A' && char <= 'Z' {
      // calculate position
      actualPosition := int(char - 'A')
      newPosition := actualPosition + 14
      if newPosition < len(alphabet2) {
        newStr += string(alphabet2[newPosition])
      } else {
        // calculate offset (how far past the end)
        offset := newPosition - len(alphabet2)
        newStr += string(alphabet2[offset])
      }
    } else {
      newStr += string(char)
    }
  }
  return newStr
}
