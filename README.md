# Go Tutorial - Lesson 28: Context

This repository contains the source code for **Go Tutorial for Beginners #28 - Context**.

## Files

- `context_basics.go` - context.Background(), context.TODO(), passing context to functions
- `context_cancel.go` - context.WithCancel(), cancellation propagation to goroutines
- `context_timeout.go` - context.WithTimeout(), context.WithDeadline(), automatic cancellation
- `context_values.go` - context.WithValue(), typed keys, request-scoped data

## Running the Examples

```bash
go run context_basics.go
go run context_cancel.go
go run context_timeout.go
go run context_values.go
```

## Watch the Tutorial

[Go Tutorial for Beginners #28 - Context](https://youtube.com/@CelesteAI)

## License

MIT License - Feel free to use this code for learning!
