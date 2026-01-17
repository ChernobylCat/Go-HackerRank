package easy

func SparseArray(stringList []string, queries []string) []int {
	var x []int
	for i := 0; i < len(queries); i++ {
		x = append(x, 0)
	}

	for i := range stringList {
		for j := range queries {
			if queries[j] == stringList[i] {
				x[j] = x[j] + 1
			}
		}
	}

	return x
}
