package main

import (
	"fmt"
	"net/http"
	"runtime"
	"strconv"
	"strings"
	"math"
)

func main() {
	fmt.Printf("Go version: %s\n", runtime.Version())

	http.Handle("/", http.FileServer(http.Dir("public/")))
	http.HandleFunc("/cal03", cal03handler)

	fmt.Println("Launch server...")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("Failed to launch server: %v", err)
	}
}

func cal03handler(w http.ResponseWriter, r *http.Request) {
	var sum, tt int
	if err := r.ParseForm(); err != nil {
		fmt.Println("errorだよ")
	}
	tokuten := strings.Split(r.FormValue("dd"), ",")

	var distribution [10]int

	for i := range tokuten {
		tt, _ = strconv.Atoi(strings.Trim(tokuten[i], " "))
		index := int(math.Floor(float64(tt) / 10))
		if index >= 10 {
			index = 9
		}
		distribution[index]++
		sum += tt
	}

	fmt.Fprint(w, "平均: ")
	fmt.Fprintln(w, float64(sum) / float64(len(tokuten)))
	fmt.Fprintln(w, "得点分布: ")

	for i := len(distribution) - 1; i >= 0; i-- {
		fmt.Fprintln(w, i * 10, "点以上: ", distribution[i], "人")
	}
}
