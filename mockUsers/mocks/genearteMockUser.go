package mocks

import (
	"fmt"
	"math/rand"

	"github.com/google/uuid"
)

func GenerateMockUsers() User {
	fmt.Println("Generating user")
	return User{
		ID:  uuid.New().String(),
		Ans: bool(rand.Int31()%2 == 0),
	}
}
