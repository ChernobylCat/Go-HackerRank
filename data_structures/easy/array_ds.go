package easy

func ReverseArray(a []int32) []int32 {
	x := len(a)
	var m []int32
	for i := x - 1; i != -1; i-- {
		m = append(m, a[i])
	}
	return m
}
