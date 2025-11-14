package main

import (
	"fmt"
	"sort"
)

/*
	合并区间：以数组 intervals 表示若干个区间的集合，其中单个区间为 intervals[i] = [starti, endi] 。
	请你合并所有重叠的区间，并返回一个不重叠的区间数组，该数组需恰好覆盖输入中的所有区间。
	可以先对区间数组按照区间的起始位置进行排序，然后使用一个切片来存储合并后的区间，遍历排序后的区间数组，
	将当前区间与切片中最后一个区间进行比较，如果有重叠，则合并区间；如果没有重叠，则将当前区间添加到切片中。
*/

func main() {
	intervals := [][]int{{8, 10}, {15, 18}, {2, 6}, {1, 3}}
	//intervals := [][]int{{4, 5}, {1, 4}}
	//intervals := [][]int{{4, 7}, {1, 4}}

	its := merge(intervals)
	fmt.Println(its)
}

func merge(intervals [][]int) [][]int {
	//按照区间起始值升序排序
	sortIntervalStartValue(intervals)

	//存储合并后的区间
	var merged [][]int
	for _, interval := range intervals {
		//如果merged为空或当前区间和merged的最后一个区间不重叠, 直接添加
		if len(merged) == 0 || merged[len(merged)-1][1] < interval[0] {
			merged = append(merged, interval)
		} else {
			//合并区间, 更新merged的最后一个区间的结束位置
			merged[len(merged)-1][1] = max(merged[len(merged)-1][1], interval[1])
		}
	}
	return merged
}

func sortIntervalStartValue(intervals [][]int) {
	sort.Slice(intervals, func(i, j int) bool {
		//区间起始值不同, 按区间起始值升序排序
		if intervals[i][0] != intervals[j][0] {
			return intervals[i][0] < intervals[j][0]
		} else {
			//区间起始值相同, 按区间结束值升序排序
			return intervals[i][1] < intervals[j][1]
		}
	})
}
