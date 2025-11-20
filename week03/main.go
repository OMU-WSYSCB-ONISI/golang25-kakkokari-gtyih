// 課題 8-C
package main

import (
	"fmt"
	"math/rand"
	"net/http"
	"time"
)
func main() {
	http.HandleFunc("/hello", hellohandler)
	http.HandleFunc("/now", nowhandler)
	http.HandleFunc("/webfortune", webfortuneHandler)

	http.ListenAndServe(":8080", nil)
}

func hellohandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "こんにちは from Codespace !")
}

func nowhandler(w http.ResponseWriter, r *http.Request) {
	jst, _ := time.LoadLocation("Asia/Tokyo")
	fmt.Fprintln(w, (time.Now().In(jst)).Format("2006年01月02日 15:04:05"))
}

func webfortuneHandler(w http.ResponseWriter, r *http.Request) {
	seed := time.Now().UnixNano()
	randInstance := rand.New(rand.NewSource(seed))

	fortunes := []string{
		"大吉",
		"中吉",
		"吉",
		"凶",
	}

	rd := randInstance.Intn(len(fortunes))

	fmt.Fprintln(w, "今日の運勢は" + fortunes[rd] + "です")
}
