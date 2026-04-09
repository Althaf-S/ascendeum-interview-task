package main

import (
	"context"
	"fmt"
	"math/rand"
	"time"
	// "github.com/gin-gonic/gin"
)

type UserData struct {
	UserId string
	Answer string
}

type Result struct {
	UserDetail UserData
	IsCorrect  bool
}

func generateMockUsers(n int) []UserData {
	users := make([]UserData, n)
	for i := 0; i < n; i++ {
		users[i] = UserData{
			UserId: fmt.Sprintf("user_%d", i),
			Answer: "some_answer",
		}
	}
	return users
}

func processUser(ctx context.Context, user UserData, resultCh chan<- Result) { // Mock User engine
	// simulate random delay
	delay := time.Duration(rand.Intn(991)+10) * time.Millisecond

	select {
	case <-time.After(delay):
	case <-ctx.Done():
		return
	}

	// simulate correctness
	isCorrect := rand.Intn(2) == 1 // adding random correct value
	if !isCorrect {
		return
	}

	// try sending result (only first one matters)
	select {
	case resultCh <- Result{
		UserDetail: UserData{
			UserId: user.UserId,
			Answer: user.Answer,
		},
		IsCorrect: true,
	}:
	case <-ctx.Done():
		return
	}
}

func findWinner(users []UserData) *Result { // Game Engine
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	resultCh := make(chan Result, 1)

	for _, user := range users {
		go processUser(ctx, user, resultCh)
	}

	select {
	case winner := <-resultCh:
		cancel() // stop all other goroutines
		return &winner

	case <-time.After(2 * time.Second):
		// no correct answer found within time
		cancel()
		return nil
	}
}

//Below is the api part of challenge this is commented out because
// this is done to showcase how the api will work where user could
// input the data as well as the system will mock the data
// other than that this api will break because of inavailablity of go.mod and go.sum
// But the mocking next main will work

// to run the program please do use go run test1.go

// func main() { // when running as server this main function will work and api will be available
// 	rand.Seed(time.Now().UnixNano())
// 	r := gin.Default()

// 	// POST /submit → user can submit single answer
// 	r.POST("/submit", func(c *gin.Context) {
// 		var user UserData
// 		if err := c.ShouldBindJSON(&user); err != nil {
// 			c.JSON(400, gin.H{"error": err.Error()})
// 			return
// 		}

// 		// Here we run the mock simulation including this user
// 		users := generateMockUsers(1000)
// 		users = append(users, user) // include real user in simulation

// 		start := time.Now()
// 		winner := findWinner(users)
// 		elapsed := time.Since(start)

// 		if winner != nil {
// 			c.JSON(200, gin.H{
// 				"winner": winner.UserDetail.UserId,
// 				"answer": winner.UserDetail.Answer,
// 				"time":   elapsed.String(),
// 			})
// 			return
// 		}

// 		c.JSON(200, gin.H{
// 			"winner": nil,
// 			"time":   elapsed.String(),
// 		})
// 	})

// 	// Run server
// 	r.Run(":8080")
// }

// to run the program please do use go run test1.go
// please do refer above for hashed code snippet for api module

func main() {
	// seed randomness
	rand.Seed(time.Now().UnixNano())

	// generate 1000 mock users
	users := generateMockUsers(1000)

	start := time.Now()

	// find winner
	winner := findWinner(users)

	elapsed := time.Since(start)

	if winner != nil {
		fmt.Println("Winner:", winner.UserDetail.UserId)
		fmt.Println("Answer:", winner.UserDetail.Answer)
	} else {
		fmt.Println("No winner found")
	}

	fmt.Println("Execution time:", elapsed)
}
