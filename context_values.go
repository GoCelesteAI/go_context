package main

import (
  "context"
  "fmt"
)

// Define typed keys to avoid collisions
type contextKey string

const (
  userKey    contextKey = "user"
  requestKey contextKey = "requestID"
)

// Simulate middleware that adds values
func authenticate(ctx context.Context, username string) context.Context {
  return context.WithValue(ctx, userKey, username)
}

func addRequestID(ctx context.Context, id string) context.Context {
  return context.WithValue(ctx, requestKey, id)
}

// Handler reads values from context
func handleRequest(ctx context.Context) {
  user, ok := ctx.Value(userKey).(string)
  if !ok {
    fmt.Println("No user in context")
    return
  }

  reqID, _ := ctx.Value(requestKey).(string)
  fmt.Printf("User: %s, Request: %s\n", user, reqID)
}

func main() {
  // Start with background context
  ctx := context.Background()

  // Build context through middleware chain
  ctx = authenticate(ctx, "alice")
  ctx = addRequestID(ctx, "req-123")

  fmt.Println("=== Request 1 ===")
  handleRequest(ctx)

  // Second request with different values
  ctx2 := context.Background()
  ctx2 = authenticate(ctx2, "bob")
  ctx2 = addRequestID(ctx2, "req-456")

  fmt.Println("=== Request 2 ===")
  handleRequest(ctx2)

  // Missing user shows graceful handling
  fmt.Println("=== No User ===")
  handleRequest(context.Background())
}

