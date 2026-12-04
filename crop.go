package main

func largestRectangle(r Raster) Box {
	height := make([]int, r.W+1)
	best := Box{}
	for y := 0; y < r.H; y++ {
		for x := 0; x < r.W; x++ {
			if r.Valid[y][x] {
				height[x]++
			} else {
				height[x] = 0
			}
		}
		stack := []int{}
		for x := 0; x <= r.W; x++ {
			for len(stack) > 0 && height[stack[len(stack)-1]] > height[x] {
				i := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				left := 0
				if len(stack) > 0 {
					left = stack[len(stack)-1] + 1
				}
				box := Box{left, y - height[i] + 1, x - left, height[i]}
				if box.W*box.H > best.W*best.H {
					best = box
				}
			}
			stack = append(stack, x)
		}
	}
	return best
}
