package main

import (
  "context"
  "fmt"
  "time"
)

func worker(ctx context.Context, id int) {
  for i := 1; ; i++ {
    select {
    case <-ctx.Done():
      fmt.Printf("Worker %d stopped: %v\n", id, ctx.Err())
      return
    default:
      fmt.Printf("Worker %d: task %d\n", id, i)
      time.Sleep(300 * time.Millisecond)
    }
  }
}

func main() {
  // Create cancellable context
  ctx, cancel := context.WithCancel(context.Background())

  // Launch workers
  go worker(ctx, 1)
  go worker(ctx, 2)

  // Let them work for 1 second
  time.Sleep(1 * time.Second)

  fmt.Println("\nCalling cancel()...")
  cancel()

  // Give workers time to finish
  time.Sleep(500 * time.Millisecond)

  fmt.Println("\nContext error:", ctx.Err())
  fmt.Println("Done channel closed:", ctx.Done() != nil)
}

