// Package natural 提供自然排序比较：字符串中的连续数字按数值大小比较，
// 例如 高三(2)班 < 高三(10)班。
package natural

import "unicode"

// Compare 比较两个字符串的自然顺序，返回 -1/0/1。
func Compare(a, b string) int {
	ar := []rune(a)
	br := []rune(b)
	i, j := 0, 0
	for i < len(ar) && j < len(br) {
		if unicode.IsDigit(ar[i]) && unicode.IsDigit(br[j]) {
			si := i
			for i < len(ar) && unicode.IsDigit(ar[i]) {
				i++
			}
			sj := j
			for j < len(br) && unicode.IsDigit(br[j]) {
				j++
			}
			na := trimLeadingZeros(ar[si:i])
			nb := trimLeadingZeros(br[sj:j])
			if len(na) != len(nb) {
				if len(na) < len(nb) {
					return -1
				}
				return 1
			}
			if string(na) != string(nb) {
				if string(na) < string(nb) {
					return -1
				}
				return 1
			}
			continue
		}
		if ar[i] != br[j] {
			if ar[i] < br[j] {
				return -1
			}
			return 1
		}
		i++
		j++
	}
	if len(ar)-i == len(br)-j {
		return 0
	}
	if len(ar)-i < len(br)-j {
		return -1
	}
	return 1
}

// Less 判断 a 是否应排在 b 之前。
func Less(a, b string) bool {
	return Compare(a, b) < 0
}

func trimLeadingZeros(runes []rune) []rune {
	idx := 0
	for idx < len(runes)-1 && runes[idx] == '0' {
		idx++
	}
	return runes[idx:]
}
