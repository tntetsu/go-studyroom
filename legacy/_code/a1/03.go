type Interface interface {
    Len() int // コレクション内の要素数
    Less(i, j int) bool // i番目の要素がj番目要素の前に並び替えるべきか
    Swap(i, j int) // インデックスi,jの要素を入れ替える
}
