package game

import (
	"fmt"
	"net/http"
	"sync"
	"sync/atomic"

	"github.com/gin-gonic/gin"
)

var mu sync.Mutex

// var correctCount atomic.Uint64
var incorrectCount int64
var correctCount int64

func Engine(c *gin.Context) {

	mu.Lock()
	defer mu.Unlock()
	var User struct {
		ID  string `json:"id"`
		Ans bool   `json:"ans"`
	}

	if err := c.BindJSON(&User); err != nil {
		fmt.Println("Erro while biinding JSON")
	}

	if User.Ans {
		atomic.AddInt64(&correctCount,1)
		if correctCount == 1 {
			fmt.Printf("Winner : %v\n", User)
		}
		// atomic.StoreInt64(&incorrectCount,0)
		c.JSON(http.StatusOK, gin.H{
			"message": "Winner found",
			"Winner": gin.H{
				"ID":  User.ID,
				"Ans": User.Ans,
			},
		})
	}

	if !User.Ans {
		atomic.AddInt64(&incorrectCount,1)
		c.JSON(http.StatusNotFound, gin.H{
			"message": "Winner not found yet",
		})
	}

	if correctCount + incorrectCount == 1000 {
		fmt.Println("Correct answers ", correctCount)
		fmt.Println("Incorrect answers ", incorrectCount)
	}
}
