func combinationSum2(candidates []int, target int) [][]int {
	sort.Slice(candidates, func(i, j int)bool {
		return candidates[i] < candidates[j]
	})

	return dfs(candidates, 0, target)
}

func dfs(candidates []int, index int, target int) [][]int {

	finalResult := make([][]int, 0)

	for i:=index; i<len(candidates); i++ {
		if candidates[i] > target {
			break
		}
		if (i>index && candidates[i] == candidates[i-1]) {
			continue
		}
		if candidates[i] == target {
			finalResult = append(finalResult, []int{candidates[i]})
			break
		}


		intResult := dfs(candidates, i+1, target-candidates[i])
		if len(intResult) > 0 {
			for _, item := range intResult {
				finalResult = append(finalResult, append(item, candidates[i]))
			}
		}

	}

	return finalResult
}
