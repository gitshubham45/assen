package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"mockUsers/mocks"
	"net/http"
	"sync"
	"time"
)

var mu sync.Mutex

func SendAnswer(wg *sync.WaitGroup) {
	defer wg.Done()

	mu.Lock()
	defer mu.Unlock()

	fmt.Println("Sending answer")

	user := mocks.GenerateMockUsers()

	fmt.Println(user)

	jsonData, err := json.Marshal(&user)
	if err != nil {
		fmt.Printf("erro marshalling user to json %s", err)
	}

	time.Sleep(10 * time.Millisecond)
	resp, err := http.Post("http://localhost:8000/submit", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		fmt.Printf("Error sending requst: %s", err)
	}

	defer resp.Body.Close()

	// statusCode := resp.StatusCode
	// if statusCode == 200 {
	// 	found<-true
	// 	// wg.Done()
	// }
}

func main() {
	var wg sync.WaitGroup

	// found := make(chan bool,1)

	n := 1000

	for i := 1; i <= n; i++ {
		wg.Add(1)
		go SendAnswer(&wg)
	}

	// <-found
	wg.Wait()

	// time.Sleep(2 * time.Second)
}
