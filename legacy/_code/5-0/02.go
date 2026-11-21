func main() {
    textbox.Clear()
    t1 := New(3,3,70,4, text)
    go t1.Play()
    t2 := textbox.New(3,8,70,4)   // キー入力エコー用テキストボックス
    t3 := textbox.New(3,13,70,4)  // メッセージ表示用テキストボックス
    keyin := bufio.NewReader(os.Stdin)
    for i:=0; i < len(text)+1; i++ {
        c,_:= keyin.ReadByte()
        if c == '\n' {
            t2.Puts("[Enter]")
        } else {
            t2.Putc(c)
        }
        if c == '\n' && i == len(text) {
            t3.Puts("おめでとう！ 成功です．")
            break
        } else if i < len(text) && c != text[i]  || c != '\n' && i == len(text) {
        // 途中で間違えた || 最後に[Enter]以外のキーを押した
            t3.Puts("残念でした．キーが違います．")
            break
        }
    }
}
