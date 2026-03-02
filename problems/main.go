package main

//	func printDecimalToRecurring(num1, num2 int) string {
//		var result strings.Builder
//
//		num := int64(num1)
//		den := int64(num2)
//
//		divident := num / den
//		remainder := num % den
//
//		result.WriteString(strconv.FormatInt(divident, 10))
//		if remainder == 0 {
//			return result.String()
//		}
//		result.WriteRune('.')
//		remMap := make(map[int64]int)
//		for remainder != 0 {
//			if pos, found := remMap[remainder]; found {
//				str := result.String()
//				return str[:pos] + "(" + str[pos:] + ")"
//			}
//
//			remMap[remainder] = result.Len()
//
//			remainder *= 10
//			digit := remainder / den
//			result.WriteString(strconv.FormatInt(digit, 10))
//			remainder %= den
//		}
//
//		return result.String()
//	}
type LRUCache struct {
}

func main() {
	// This is a placeholder for the main function.
	// The actual implementation of the problem solutions would go here.
	//fmt.Println(printDecimalToRecurring(1, 3))
}
