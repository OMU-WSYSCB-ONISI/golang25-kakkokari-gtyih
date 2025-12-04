package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"os"
	"runtime"
	"time"
)

const saveFile = "public/memos.json" // データファイルの保存先（JSON配列）
const cookieName = "csrf_token" // CSRF TokenのCookieの名前

type Memo struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}

func main() {
	fmt.Printf("Go version: %s\n", runtime.Version())

	http.HandleFunc("/hello", hellohandler)
	http.HandleFunc("/memo", memo)
	http.HandleFunc("/mwrite", mwrite)

	fmt.Println("Launch server...")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("Failed to launch server: %v", err)
	}
}

func hellohandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "こんにちは from Codespace !")
}

// CSRFトークンを取得または作成してクッキーにセットする
func getOrCreateToken(w http.ResponseWriter, r *http.Request) string {
	if c, err := r.Cookie(cookieName); err == nil && c.Value != "" {
		return c.Value
	}
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return ""
	}
	token := hex.EncodeToString(b)
	c := &http.Cookie{
		Name:     cookieName, // 名前
		Value:    token,      // 値
		Path:     "/",
		HttpOnly: true,       // JSから読み書きできないように
		SameSite: http.SameSiteStrictMode, // 同じサイト内で完結するリクエストでしか送信されないように
	}
	http.SetCookie(w, c)
	return token
}

// ランダムな id を生成
func genID() string {
	b := make([]byte, 12)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b)
}

// memos をファイルから読み込む（無ければ空配列）
func loadMemos() ([]Memo, error) {
	// ファイルが無ければ空スライスを返す
	data, err := os.ReadFile(saveFile)
	if err != nil {
		if os.IsNotExist(err) {
			return []Memo{}, nil
		}
		return nil, err
	}
	if len(data) == 0 {
		return []Memo{}, nil
	}
	var ms []Memo
	if err := json.Unmarshal(data, &ms); err != nil {
		return nil, err
	}
	return ms, nil
}

func saveMemos(ms []Memo) error {
	// ディレクトリを作る
	if err := os.MkdirAll("public", 0755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(ms, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(saveFile, data, 0644)
}

func memo(w http.ResponseWriter, r *http.Request) {
	// データファイルを開く（JSON配列として読み込む）
	ms, err := loadMemos()
	if err != nil {
		http.Error(w, "Failed to load memos", http.StatusInternalServerError)
		return
	}

	// CSRFトークンを取得（無ければ作成してクッキーにセット）
	token := getOrCreateToken(w, r)

	// HTMLのフォームを返す（一覧、新規、編集、削除用フォーム。すべて POST）
	s := "<html><head><meta charset='utf-8' /><style>textarea{width:99%;height:120px;} .memo{border:1px solid #ccc;padding:8px;margin:8px 0;}</style></head><body>"
	s += "<h1>メモ</h1>"

	// 新規作成フォーム
	s += "<h2>新規メモ</h2>"
	s += "<form method='post' action='/mwrite'>"
	s += "<textarea name='text'></textarea>"
	s += "<input type='hidden' name='action' value='create' />"
	s += "<input type='hidden' name='csrf' value='" + token + "' />"
	s += "<br/><input type='submit' value='作成' />"
	s += "</form>"

	// 一覧表示（各メモに編集フォームと削除フォーム）
	s += "<h2>メモ一覧</h2>"
	for _, m := range ms {
		escapedContent := html.EscapeString(m.Text)
		escapedId := html.EscapeString(m.ID) // サニタイズしなくても問題ないはずではあるけど一応
		s += "<div class='memo'>"
		s += "<h3>ID: " + escapedId + "</h3>"
		// 編集フォーム
		s += "<form method='post' action='/mwrite'>"
		s += "<p><textarea name='text'>" + escapedContent + "</textarea></p>"
		s += "<input type='hidden' name='id' value='" + m.ID + "' />"
		s += "<input type='hidden' name='action' value='edit' />"
		s += "<input type='hidden' name='csrf' value='" + token + "' />"
		s += "<p><input type='submit' value='更新' /></p>"
		s += "</form>"
		s += "<hr/>"
		// 削除フォーム
		s += "<form method='post' action='/mwrite'>"
		s += "<input type='hidden' name='id' value='" + m.ID + "' />"
		s += "<input type='hidden' name='action' value='delete' />"
		s += "<input type='hidden' name='csrf' value='" + token + "' />"
		s += "<p><input type='submit' value='削除' /></p>"
		s += "</form>"
		s += "</div>"
	}

	if len(ms) == 0 {
		s += "<p>現在保存されているメモはありません。新規追加してください</p>"
	}

	s += "</body></html>"

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(s))
}

func mwrite(w http.ResponseWriter, r *http.Request) {
	// POST のみ許可
	if r.Method != "POST" {
		http.Error(w, "不正なリクエストです。", http.StatusMethodNotAllowed)
		return
	}

	// 投稿されたフォームを解析
	if err := r.ParseForm(); err != nil {
		http.Error(w, "フォームのデータの解析に失敗しました", http.StatusBadRequest)
		return
	}

	// CSRFトークン検証
	formToken := r.FormValue("csrf")
	cookie, err := r.Cookie("csrf_token")
	if err != nil || cookie.Value == "" || formToken == "" || cookie.Value != formToken {
		http.Error(w, "CSRFトークンが入力されていないか、不正です。フォームから投稿してください。", http.StatusForbidden)
		return
	}

	action := r.FormValue("action")
	id := r.FormValue("id")
	text := r.FormValue("text")

	ms, err := loadMemos()
	if err != nil {
		http.Error(w, "Failed to load memos", http.StatusInternalServerError)
		return
	}

	switch action {
		case "create":
			if text == "" {
				http.Error(w, "フォームから投稿してください", http.StatusBadRequest)
				return
			}
			newMemo := Memo{ID: genID(), Text: text}
			ms = append(ms, newMemo)
			if err := saveMemos(ms); err != nil {
				http.Error(w, "メモの保存に失敗しました", http.StatusInternalServerError)
				return
			}
			fmt.Println("create: " + newMemo.ID)
		case "edit":
			if id == "" {
				http.Error(w, "IDが必要です", http.StatusBadRequest)
				return
			}
			edited := false
			for i := range ms {
				if ms[i].ID == id {
					ms[i].Text = text
					edited = true
					break
				}
			}
			if !edited {
				http.Error(w, "指定のメモが見つかりません", http.StatusNotFound)
				return
			}
			if err := saveMemos(ms); err != nil {
				http.Error(w, "メモの保存に失敗しました", http.StatusInternalServerError)
				return
			}
			fmt.Println("edit: " + id)
		case "delete":
			if id == "" {
				http.Error(w, "IDが必要です", http.StatusBadRequest)
				return
			}
			newMs := make([]Memo, 0, len(ms))
			deleted := false
			for _, m := range ms {
				if m.ID == id {
					deleted = true
					continue
				}
				newMs = append(newMs, m)
			}
			if !deleted {
				http.Error(w, "指定のメモが見つかりません", http.StatusNotFound)
				return
			}
			if err := saveMemos(newMs); err != nil {
				http.Error(w, "Failed to save memo", http.StatusInternalServerError)
				return
			}
			fmt.Println("delete: " + id)
		default:
			http.Error(w, "Invalid action", http.StatusBadRequest)
			return
	}

	// POST後は303でリダイレクトして戻る
	http.Redirect(w, r, "/memo", http.StatusSeeOther)
}
