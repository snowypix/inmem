package main

import (
	"fmt"
	"net/http"
	"strconv"
)

func fib(n int) int {
	if n <= 1 {
		return n
	}
	a, b := 0, 1
	for i := 2; i <= n; i++ {
		a, b = b, a+b
	}
	return b
}

func handler(w http.ResponseWriter, r *http.Request) {
	nStr := r.URL.Path[len("/fib/"):]
	n, err := strconv.Atoi(nStr)
	if err != nil {
		http.Error(w, "Invalid number", http.StatusBadRequest)
		return
	}
	result := fib(n)
	fmt.Fprintf(w, "%d", result)
}

func main() {
	http.HandleFunc("/fib/", handler)
	http.ListenAndServe(":5000", nil)
}
