package main

import (
    "fmt"
    "sort"
)

// ---------------------------- AKB48 ----------------------------
type AKB48 struct{
    name string // 名前
    furigana string // ふりがな
    numOfVote int // 得票数
    team string // チーム
}
func (a AKB48) SayHello() string {
    return "こんにちは，" + a.name + "です．"
}
func (a AKB48) SayTeam() string {
    return "AKB48のチーム" + a.team + "所属です．"
}
func (a AKB48) GetNumOfVote() int {
    return a.numOfVote
}

// ---------------------------- SKE48 ----------------------------
type SKE48 struct {
    name string // 名前
    furigana string // ふりがな
    numOfVote int // 得票数
    team string // チーム
}
func (s SKE48) SayHello() string {
    return "こんにちは，" + s.name + "です．"
}
func (SKE48) SayGroup() string {
    return "SKE48所属です．"
}
func (s SKE48) GetNumOfVote() int {
    return s.numOfVote
}

// ---------------------------- NMB48 ----------------------------
type NMB48 struct {
    name string // 名前
    furigana string // ふりがな
    numOfVote int // 得票数
    team string // チーム
}
func (n NMB48) SayHello() string {
    return "こんにちは，NMB48の" + n.name + "です．"
}
func (n NMB48) GetNumOfVote() int {
    return n.numOfVote
}

// ---------------------- メンバー，総選挙 ----------------------
type Member interface {
    SayHello() string
    GetNumOfVote() int
}
type Election []Member // 総選挙の結果を管理するスライス
func (s Election) Len() int {
    return len(s)
}
func (s Election) Less(i, j int) bool {
    return s[i].GetNumOfVote() > s[j].GetNumOfVote()
}
func (s Election) Swap(i, j int) {
    s[i], s[j] = s[j], s[i]
}

// ---------------------------- main ----------------------------
func main() {
    the3rd := Election{
        AKB48{"前田敦子","まえだあつこ",139892,"A"},
        AKB48{"篠田麻里子","しのだまりこ",60539,"A"},
        AKB48{"小嶋陽菜","こじまはるな",52920,"A"},
        AKB48{"高橋みなみ","たかはしみなみ",52790,"A"},
        AKB48{"指原莉乃","さしはらりの",45227,"A"},
        AKB48{"高城亜樹","たかじょうあき",31009,"A"},
        AKB48{"倉持明日香","くらもちあすか",12387,"A"},
        AKB48{"仲川遥香","なかがわはるか",10854,"A"},
        AKB48{"多田愛佳","おおたあいか",9910,"A"},
        AKB48{"大家志津香","おおやしづか",7264,"A"},
        AKB48{"前田亜美","まえだあみ",5220,"A"},

        AKB48{"大島優子","おおしまゆうこ",122843,"K"},
        AKB48{"板野友美","いたのともみ",50403,"K"},
        AKB48{"宮澤佐江","みやざわさえ",33500,"K"},
        AKB48{"峯岸みなみ","みねぎしみなみ",26070,"K"},
        AKB48{"秋元才加","あきもとさやか",17154,"K"},
        AKB48{"横山由依","よこやまゆい",16455,"K"},
        AKB48{"梅田彩佳","うめだあやか",11860,"K"},
        AKB48{"仁藤萌乃","にとうもえの",6288,"K"},
        AKB48{"松井咲子","まついさきこ",5020,"K"},
        AKB48{"藤江れいな","ふじえれいな",4698,"K"},

        AKB48{"柏木由紀","かしわぎゆき",74252,"B"},
        AKB48{"渡辺麻友","わたなべまゆ",59118,"B"},
        AKB48{"北原里英","きたはらりえ",27957,"B"},
        AKB48{"河西智美","かさいともみ",22857,"B"},
        AKB48{"佐藤亜美菜","さとうあみな",16574,"B"},
        AKB48{"増田有華","ますだゆか",14137,"B"},
        AKB48{"平嶋夏海","ひらじまなつみ",9742,"B"},
        AKB48{"宮崎美穂","みやざきみほ",9271,"B"},
        AKB48{"小森美果","こもりみか",6120,"B"},
        AKB48{"佐藤すみれ","さとうすみれ",5438,"B"},

        AKB48{"大場美奈","おおばみな",5411,"4"},
        AKB48{"市川美織","いちかわみおり",4928,"4"},

        SKE48{"松井玲奈","まついれな",36929,"S"},
        SKE48{"松井珠理奈","まついじゅりな",27804,"S"},
        SKE48{"大矢真那","おおやまさな",6660,"S"},
        SKE48{"須田亜香里","すだあかり",5343,"S"},
        SKE48{"高柳明音","たかやなぎあかね",11674,"KII"},
        SKE48{"秦佐和子","はたさわこ",6117,"KII"},

        NMB48{"山本彩","やまもとさやか",8697,"N"},
    }

    sort.Sort(the3rd)
    for _,m := range the3rd {
        fmt.Printf("得票数 %6d: %s",m.GetNumOfVote(),m.SayHello())
        switch val := m.(type) {
            case AKB48: fmt.Printf("%s",val.SayTeam())
            case SKE48: fmt.Printf("%s",val.SayGroup())
        }
        fmt.Printf("\n")
    }
}
