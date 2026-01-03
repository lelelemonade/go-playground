package stringtest

import (
	"encoding/json"
	"fmt"
	"log"
	"testing"
)

type Person struct {
	Name  string `json:"name"`
	Age   int    `json:"age"`
	Email string `json:"email"`
}

func TestJson(t *testing.T) {
		// 创建一个 Person 实例
		person := Person{
			Name:  "Alice",
			Age:   28,
			Email: "alice@example.com",
		}
	
		// JSON 编码（Marshal）
		personJSON, err := json.Marshal(person)
		if err != nil {
			log.Fatalf("JSON Marshal error: %v", err)
		}
		fmt.Println("JSON Marshal result:", string(personJSON))
	
		// 假设我们收到了一段 JSON 字符串
		jsonData := `{"name": "Bob", "age": 35, "email": "bob@example.com"}`
	
		// JSON 解码（Unmarshal）
		var decodedPerson Person
		err = json.Unmarshal([]byte(jsonData), &decodedPerson)
		if err != nil {
			log.Fatalf("JSON Unmarshal error: %v", err)
		}
		fmt.Println("JSON Unmarshal result:", decodedPerson)
}