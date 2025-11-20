package main

import (
	"fmt"
)

func main() {
	//frogs := [][]int{
	//	{1, -1, 1, -1, 0},
	//	{-1, 1, -1, 1, -1},
	//	{1, -1, 0, -1, 1},
	//	{-1, 1, -1, 2, -1},
	//	{0, -1, 1, -1, 0},
	//}
	//frogs := [][]int{
	//	{1, -1, 0, -1, 0},
	//	{-1, 1, -1, 0, -1},
	//	{0, -1, 1, -1, 0},
	//	{-1, 2, -1, 0, -1},
	//	{0, -1, 0, -1, 0},
	//}
	//frogs := [][]int{
	//	{2, -1, 1, -1, 0},
	//	{-1, 1, -1, 0, -1},
	//	{1, -1, 1, -1, 1},
	//	{-1, 0, -1, 1, -1},
	//	{1, -1, 0, -1, 1},
	//}
	frogs := [][]int{
		{1, -1, 1, -1, 1},
		{-1, 1, -1, 1, -1},
		{1, -1, 0, -1, 1},
		{-1, 1, -1, 0, -1},
		{1, -1, 1, -1, 2},
	}
	fmt.Println(solver(frogs))
}

func solver(frogs [][]int) bool {
	i, j := 0, 0
	m := len(frogs)
	flag := true
	for i < m {
		if frogs[i][j] == 1 {
			flag = false
			if j == 4 || j == 0 {
				if j == 0 && frogs[i][j+4] == 0 && frogs[i][j+2] == 1 {
					cp := copyFrogs(frogs)
					cp[i][j] = 0
					cp[i][j+2] = 0
					cp[i][j+4] = 1
					if solver(cp) {
						fmt.Println("from : ", i, j)
						fmt.Println("to : ", i, j+4)
						return true
					}
				} else if j == 4 && frogs[i][j-4] == 0 && frogs[i][j-2] == 1 {
					cp := copyFrogs(frogs)
					cp[i][j] = 0
					cp[i][j-2] = 0
					cp[i][j-4] = 1
					if solver(cp) {
						fmt.Println("from : ", i, j)
						fmt.Println("to : ", i, j-4)
						return true
					}
				}
			}
			if i == 4 || i == 0 {
				if i == 0 && frogs[i+4][j] == 0 && frogs[i+2][j] == 1 {
					cp := copyFrogs(frogs)
					cp[i][j] = 0
					cp[i+2][j] = 0
					cp[i+4][j] = 1
					if solver(cp) {
						fmt.Println("from : ", i, j)
						fmt.Println("to : ", i+4, j)
						return true
					}
				} else if i == 4 && frogs[i-4][j] == 0 && frogs[i-2][j] == 1 {
					cp := copyFrogs(frogs)
					cp[i][j] = 0
					cp[i-2][j] = 0
					cp[i-4][j] = 1
					if solver(cp) {
						fmt.Println("from : ", i, j)
						fmt.Println("to : ", i-4, j)
						return true
					}
				}
			}
			if i+2 < m && j+2 < m && frogs[i+2][j+2] == 0 && frogs[i+1][j+1] == 1 {
				cp := copyFrogs(frogs)
				cp[i][j] = 0
				cp[i+1][j+1] = 0
				cp[i+2][j+2] = 1
				if solver(cp) {
					fmt.Println("from : ", i, j)
					fmt.Println("to : ", i+2, j+2)
					return true
				}
			}
			if i-2 >= 0 && j-2 >= 0 && frogs[i-2][j-2] == 0 && frogs[i-1][j-1] == 1 {
				cp := copyFrogs(frogs)
				cp[i][j] = 0
				cp[i-1][j-1] = 0
				cp[i-2][j-2] = 1
				if solver(cp) {
					fmt.Println("from : ", i, j)
					fmt.Println("to : ", i-2, j-2)
					return true
				}
			}
			if i+2 < m && j-2 >= 0 && frogs[i+2][j-2] == 0 && frogs[i+1][j-1] == 1 {
				cp := copyFrogs(frogs)
				cp[i][j] = 0
				cp[i+1][j-1] = 0
				cp[i+2][j-2] = 1
				if solver(cp) {
					fmt.Println("from : ", i, j)
					fmt.Println("to : ", i+2, j-2)
					return true
				}
			}
			if i-2 >= 0 && j+2 < m && frogs[i-2][j+2] == 0 && frogs[i-1][j+1] == 1 {
				cp := copyFrogs(frogs)
				cp[i][j] = 0
				cp[i-1][j+1] = 0
				cp[i-2][j+2] = 1
				if solver(cp) {
					fmt.Println("from : ", i, j)
					fmt.Println("to : ", i-2, j+2)
					return true
				}
			}
		}
		if frogs[i][j] == 2 {
			if j == 4 || j == 0 {
				if j == 0 && frogs[i][j+4] == 0 && frogs[i][j+2] == 1 {
					cp := copyFrogs(frogs)
					cp[i][j] = 0
					cp[i][j+2] = 0
					cp[i][j+4] = 2
					if solver(cp) {
						fmt.Println("from : ", i, j)
						fmt.Println("to : ", i, j+4)
						return true
					}
				} else if j == 4 && frogs[i][j-4] == 0 && frogs[i][j-2] == 1 {
					cp := copyFrogs(frogs)
					cp[i][j] = 0
					cp[i][j-2] = 0
					cp[i][j-4] = 2
					if solver(cp) {
						fmt.Println("from : ", i, j)
						fmt.Println("to : ", i, j-4)
						return true
					}
				}
			}
			if i == 4 || i == 0 {
				if i == 0 && frogs[i+4][j] == 0 && frogs[i+2][j] == 1 {
					cp := copyFrogs(frogs)
					cp[i][j] = 0
					cp[i+2][j] = 0
					cp[i+4][j] = 2
					if solver(cp) {
						fmt.Println("from : ", i, j)
						fmt.Println("to : ", i+4, j)
						return true
					}
				} else if i == 4 && frogs[i-4][j] == 0 && frogs[i-2][j] == 1 {
					cp := copyFrogs(frogs)
					cp[i][j] = 0
					cp[i-2][j] = 0
					cp[i-4][j] = 2
					if solver(cp) {
						fmt.Println("from : ", i, j)
						fmt.Println("to : ", i-4, j)
						return true
					}
				}
			}
			if i+2 < m && j+2 < m && frogs[i+2][j+2] == 0 && frogs[i+1][j+1] == 1 {
				cp := copyFrogs(frogs)
				cp[i][j] = 0
				cp[i+1][j+1] = 0
				cp[i+2][j+2] = 2
				if solver(cp) {
					fmt.Println("from : ", i, j)
					fmt.Println("to : ", i+2, j+2)
					return true
				}
			}
			if i-2 >= 0 && j-2 >= 0 && frogs[i-2][j-2] == 0 && frogs[i-1][j-1] == 1 {
				cp := copyFrogs(frogs)
				cp[i][j] = 0
				cp[i-1][j-1] = 0
				cp[i-2][j-2] = 2
				if solver(cp) {
					fmt.Println("from : ", i, j)
					fmt.Println("to : ", i-2, j-2)
					return true
				}
			}
			if i+2 < m && j-2 >= 0 && frogs[i+2][j-2] == 0 && frogs[i+1][j-1] == 1 {
				cp := copyFrogs(frogs)
				cp[i][j] = 0
				cp[i+1][j-1] = 0
				cp[i+2][j-2] = 2
				if solver(cp) {
					fmt.Println("from : ", i, j)
					fmt.Println("to : ", i+2, j-2)
					return true
				}
			}
			if i-2 >= 0 && j+2 < m && frogs[i-2][j+2] == 0 && frogs[i-1][j+1] == 1 {
				cp := copyFrogs(frogs)
				cp[i][j] = 0
				cp[i-1][j+1] = 0
				cp[i-2][j+2] = 2
				if solver(cp) {
					fmt.Println("from : ", i, j)
					fmt.Println("to : ", i-2, j+2)
					return true
				}
			}
		}
		j++
		if j >= m {
			j = 0
			i++
		}
	}
	return flag
}

func copyFrogs(src [][]int) [][]int {
	dst := make([][]int, len(src))
	for i := range src {
		dst[i] = append([]int(nil), src[i]...)
	}
	return dst
}
