package piscine

import "github.com/01-edu/z01" //z01.PrintRune

func DescendComb() {
	isFirst:= true
	for a := '9'; a >= '0'; a-- {
			for b := '9'; b >= '0'; b-- {
					for c := '9'; c >= '0'; c-- {
							for d := '9'; d >= '0'; d-- {
								if a > c || (a == c && b > d) {
									if !isFirst {
										z01.PrintRune(',')
										z01.PrintRune(' ')
									}
									isFirst = false
									z01.PrintRune(a)
									z01.PrintRune(b)
									z01.PrintRune(' ')
									z01.PrintRune(c)
									z01.PrintRune(d)
								}
							}
					}
			}
	}
}
