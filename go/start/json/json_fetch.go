package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
)

// 从 https://dummyjson.com/posts/search 进行字段检索

type PostSearchResponse struct {
	Posts []Post `json:"posts"`
	Total int    `json:"total"`
	Skip  int    `json:"skip"`
	Limit int    `json:"limit"`
}

type Post struct {
	ID        int      `json:"id"`
	Title     string   `json:"title"`
	Body      string   `json:"body"`
	Tags      []string `json:"tags"`
	Reactions Reaction `json:"reactions"`
	Views     int      `json:"views"`
	UserID    int      `json:"userId"`
}

type Reaction struct {
	Likes    int `json:"likes"`
	Dislikes int `json:"dislikes"`
}

var server_url string = "https://dummyjson.com/posts/search"

func main() {
	input := bufio.NewScanner(os.Stdin)

	for {
		fmt.Printf("(%q to exit)>>", "exit")
		s := ""

		input.Scan()
		s = input.Text()
		if s == "exit" {
			break
		}

		suffix := "?q=" + s
		link := server_url + suffix

		resp, err := http.Get(link)
		if err != nil {
			log.Fatal(err)
			continue
		}

		content, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			log.Fatal(err)
			continue
		}

		result := PostSearchResponse{}
		err = json.Unmarshal(content, &result)
		if err != nil {
			log.Fatal(err)
			continue
		}

		fmt.Printf("total: %d, skip: %d, limit: %d\n", result.Total, result.Skip, result.Limit)
		for _, p := range result.Posts {
			fmt.Printf("id=%d title=%q views=%d likes=%d tags=%v\n",
				p.ID, p.Title, p.Views, p.Reactions.Likes, p.Tags)
		}
	}
}
