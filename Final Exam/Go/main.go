package main
import "fmt"
func main() {
    var n int
    fmt.Print("Enter the number of elements: ")
    fmt.Scan(&n)
    arr := make([]int, n)
    fmt.Println("Enter values: ")
    for i := 0; i < n; i++ {
        fmt.Scan(&arr[i])
    }
    fmt.Println("Slice:", arr)
    largest := arr[0]
    smallest := arr[0]
    freq := make(map[int]int)
    for _, num := range arr {
        if num > largest {
            largest = num
        }
        if num < smallest {
            smallest = num
        }
        freq[num]++
    }
    fmt.Println("Largest:", largest)
    fmt.Println("Smallest:", smallest)
    fmt.Println("Element frequencies:")
    for num, count := range freq {
        fmt.Println(num, ":", count)
    }
	var idx int
	fmt.Println("Enter the index to remove: ")
	fmt.Scan(&idx)
	if idx>=n || idx <0 {
		fmt.Println("Invalid Index")
	} else{
		arr = append(arr[:idx], arr[idx+1:]...)
        fmt.Println("Updated slice:", arr)
	}
}
