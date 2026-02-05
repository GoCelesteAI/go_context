package main

import (
  "context"
  "fmt"
)

func doWork(ctx context.Context, name string) {
  fmt.Printf("Task: %s\n", name)
  fmt.Printf("  ctx.Err(): %v\n", ctx.Err())

  // Check if context has a deadline
  if deadline, ok := ctx.Deadline(); ok {
    fmt.Printf("  Deadline: %v\n", deadline)
  } else {
    fmt.Println("  No deadline set")
  }
}

func processRequest(ctx context.Context) {
  fmt.Println("Processing with context...")
  doWork(ctx, "database query")
  doWork(ctx, "cache lookup")
}

func main() {
  // Background: the root context, never cancelled
  bg := context.Background()
  fmt.Println("Background context created")
  doWork(bg, "background task")

  fmt.Println()

  // TODO: placeholder when unsure which context to use
  todo := context.TODO()
  fmt.Println("TODO context created")
  doWork(todo, "todo task")

  fmt.Println()

  // Pass context through function calls
  processRequest(bg)
}

