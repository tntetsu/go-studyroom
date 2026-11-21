package main
package main
import (
    "text/template"
    "net/http"
    "time"
    "fmt"
    "bufio"
    "strconv"
    "strings"
    "os"
    "log"
)
type Memo struct {
    Title    string
    Date    string
    Body    string
}
type MemoSlice []Memo
const EXPAND = 5
func LoadMemo() (memoArray MemoSlice, num int, err error) {
    f, err := os.Open("memo.txt")
    if err != nil { log.Fatal(err) }
    defer func () {
        err := f.Close()
        if err != nil { log.Fatal(err) }
    }()
    input := bufio.NewReader(f)
    line, _ := input.ReadString('\n')
    if line[0:10] != "Memo File " { log.Fatal("LoadMemo: memo.txt の形式が違います．") }
    num, _ = strconv.Atoi(line[10:len(line)-1])
    memoArray = make([]Memo, num+EXPAND)
    memos := memoArray[EXPAND:]
    for i:=0; i < num; i++ {
        line, err = input.ReadString('\n')
        memos[i].Title = line[:len(line)-1]
        line, err = input.ReadString('\n')
        memos[i].Date = line[:len(line)-1]
        line, err = input.ReadString('\n')
        memos[i].Body = line[:len(line)-1]
    }
    return
}
func (memos MemoSlice) Save() error {
    f, err := os.OpenFile("memo.txt",os.O_WRONLY,0)
    if err != nil { log.Fatal(err) }
    defer func() {
        err = f.Close()
        if err != nil { log.Fatal(err) }
    }()
    output := bufio.NewWriter(f)
    _, err = output.WriteString("Memo File "+strconv.Itoa(len(memos))+"\n")
    for i :=0; i < len(memos); i++ {
        _, err = output.WriteString(memos[i].Title+"\n")
        _, err = output.WriteString(memos[i].Date+"\n")
        _, err = output.WriteString(memos[i].Body+"\n")
    }
    output.Flush()
    return err
}
func main() {
    fmt.Println("メモサーバ スタート")
    memoArray, num, err := LoadMemo()
    if err != nil { log.Fatal(err) }
    memos := memoArray[len(memoArray)-num:]
    fmt.Println("メモファイル読み込み完了")
    http.HandleFunc("/", func (w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Content-Type", "text/html")
        t := template.Must(template.ParseFiles("memo.html"))
        err := t.Execute(w,memos)
        if err != nil {
            fmt.Println(err.Error())
        }
    })
    http.HandleFunc("/memo", func (w http.ResponseWriter, r *http.Request) {
        fmt.Println("メモした")
        title := r.FormValue("title")
        date := time.Now().Format(time.RFC3339)
        body := strings.Replace(r.FormValue("body"),"\n","<br />", -1)
        memos = memoArray[len(memoArray)-len(memos)-1:]
        memos[0] = Memo{title, date, body}
        if len(memoArray) == len(memos) {
            newMemoArray := make([]Memo,len(memoArray)+EXPAND)
            copy(newMemoArray[EXPAND:], memos)
            memoArray = newMemoArray
            err = memos.Save()
            if err != nil { log.Fatal(err) }
            fmt.Println("セーブした")
        }
        http.Redirect(w, r, "/", http.StatusFound)
    })
    http.HandleFunc("/quit", func (w http.ResponseWriter, r *http.Request) {
        err = memos.Save()
        if err != nil { log.Fatal(err) }
        fmt.Println("セーブした")
        fmt.Println("サービス終了")
        os.Exit(0)
    })
    fmt.Println("サービス開始")
    http.ListenAndServe(":10080",nil)
}
