package easy

func ArrayLeftRotation(a []int32, d int32) []int32 {
	var x []int32

	for _, k := range a[d:] {
		x = append(x, k)
	}

	for _, l := range a[:d] {
		x = append(x, l)
	}

	return x

}

func ArrayLeftRotation2(a []int32, d int32) []int32 {
	var x []int32

	return x

}
