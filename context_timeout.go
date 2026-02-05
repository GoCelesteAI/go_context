package main

import (
  "context"
  "fmt"
  "time"
)

func slowOperation(ctx context.Context, duration time.Duration) string {
  select {
  case <-time.After(duration):
    return "operation completed"
  case <-ctx.Done():
    return fmt.Sprintf("cancelled: %v", ctx.Err())
  }
}

func main() {
  // WithTimeout: cancel after duration
  fmt.Println("=== WithTimeout ===")
  ctx1, cancel1 := context.WithTimeout(context.Background(), 500*time.Millisecond)
  defer cancel1()

  // Fast operation succeeds
  result := slowOperation(ctx1, 200*time.Millisecond)
  fmt.Println("Fast:", result)

  // Slow operation times out
  ctx2, cancel2 := context.WithTimeout(context.Background(), 500*time.Millisecond)
  defer cancel2()

  result = slowOperation(ctx2, 2*time.Second)
  fmt.Println("Slow:", result)

  fmt.Println()

  // WithDeadline: cancel at specific time
  fmt.Println("=== WithDeadline ===")
  deadline := time.Now().Add(300 * time.Millisecond)
  ctx3, cancel3 := context.WithDeadline(context.Background(), deadline)
  defer cancel3()

  result = slowOperation(ctx3, 1*time.Second)
  fmt.Println("Result:", result)

  // Check the error type
  fmt.Println("Error type:", ctx3.Err())
  fmt.Println("Is DeadlineExceeded:", ctx3.Err() == context.DeadlineExceeded)
}

