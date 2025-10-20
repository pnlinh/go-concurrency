# Go Concurrency Examples

This repository contains simple examples demonstrating concurrency features in Go. Each file showcases a different concurrency primitive or pattern, making it easy to learn and experiment with Go's powerful concurrency model.

## Prerequisites
- Go 1.18 or newer
- A terminal (macOS, Linux, or Windows)

## How to Run
Clone the repository and run any example using the `go run` command:

```sh
go run 01-goroutine.go
```
Replace the filename with any of the examples below to run a different demo.

## Examples

- **01-goroutine.go**: Demonstrates basic usage of goroutines for concurrent execution.
- **02-waitgroup.go**: Shows how to use `sync.WaitGroup` to wait for multiple goroutines to finish.
- **03-channel.go**: Introduces channels for communication between goroutines.
- **04-select.go**: Explains the `select` statement for working with multiple channels.
- **05-fib.go**: Calculates Fibonacci numbers concurrently using goroutines and channels.

## License
This project is licensed under the MIT License.

