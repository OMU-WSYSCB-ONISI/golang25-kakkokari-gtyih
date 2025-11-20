// 課題 8-D
package main

import (
	"fmt"
	"net/http"
	"time"
)
func main() {
	http.HandleFunc("/hello", hellohandler)
	http.HandleFunc("/now", nowhandler)
	http.HandleFunc("/info", infoHandler)

	http.ListenAndServe(":8080", nil)
}

func hellohandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "こんにちは from Codespace !")
}

func nowhandler(w http.ResponseWriter, r *http.Request) {
	jst, _ := time.LoadLocation("Asia/Tokyo")
	fmt.Fprintln(w, (time.Now().In(jst)).Format("2006年01月02日 15:04:05"))
}

func infoHandler(w http.ResponseWriter, r *http.Request) {
	var headers map[string][]string = r.Header
	jst, _ := time.LoadLocation("Asia/Tokyo")
	jstString := (time.Now().In(jst)).Format("2006年01月02日 15:04:05")
	uaString := headers["User-Agent"][0]

	fmt.Fprintln(w, "今の時刻は" + jstString + "で、利用しているブラウザは" + uaString + "ですね")
}
