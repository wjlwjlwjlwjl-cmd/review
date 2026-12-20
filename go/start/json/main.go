package main

import (
	"encoding/json"
	"fmt"
	"log"
	"strings"
)

// 结构体 + tag 是 Go JSON 的灵魂:
// 字段名默认就是 JSON key(所以首字母必须大写, 未导出字段自动忽略);
// json:"xxx" 改名, ",omitempty" 零值不输出。
type Movie1 struct {
	Title  string   `json:"title"`
	Year   int      `json:"released"`
	Color  bool     `json:"color,omitempty"`
	Actors []string `json:"actors"`
}

func main1() {
	movies := []Movie1{
		{Title: "Casablanca", Year: 1942, Color: false, Actors: []string{"Humphrey Bogart", "Ingrid Bergman"}},
		{Title: "Cool Hand Luke", Year: 1967, Color: true, Actors: []string{"Paul Newman"}},
	}

	// 编组(Marshal): 返回 []byte, 紧凑无缩进; 有 error 返回值
	data, err := json.Marshal(movies)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("== Marshal ==")
	fmt.Println(string(data))

	// 要好看用 MarshalIndent(prefix, indent)
	pretty, _ := json.MarshalIndent(movies, "", "  ")
	fmt.Println("\n== MarshalIndent ==")
	fmt.Println(string(pretty))

	// 解码(Unmarshal): 必须传指针(值语义), 且只声明关心的字段就能选择性解码
	var titles []struct {
		Title string
	}
	if err := json.Unmarshal(data, &titles); err != nil {
		log.Fatal(err)
	}
	fmt.Println("\n== Unmarshal 选择性解码只取 Title ==")
	fmt.Println(titles)

	// 流式解码: NewDecoder 从 io.Reader 读, 不必先读成 []byte
	fmt.Println("\n== Decoder 流式解码 ==")
	// 对 JSON 数组用流式时: 先读开括号再逐项 Decode
	dec := json.NewDecoder(strings.NewReader(string(data)))
	_, _ = dec.Token() // 吃掉 '['
	for dec.More() {
		var m Movie1
		if err := dec.Decode(&m); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("title=%s year=%d\n", m.Title, m.Year)
	}
}
