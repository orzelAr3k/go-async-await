package main

import (
	"fmt"
	"runtime/debug"
	"time"
)

type Future[T any] struct {
	await func() (T, error)
}

func (f *Future[T]) Await() (T, error) {
	return f.await()
}

func Async[T any](f func() (T, error)) *Future[T] {
	var result T
	var err error

	done := make(chan struct{})

	go func() {
		defer func() {
			// handle panic error
			if r := recover(); r != nil {
				switch x := r.(type) {
				case error:
					err = fmt.Errorf("panic in worker: %w\n%s", x, debug.Stack())
				default:
					err = fmt.Errorf("panic in worker: %v\n%s", x, debug.Stack())
				}

			}
			close(done)
		}()
		result, err = f()
	}()

	return &Future[T]{
		await: func() (T, error) {
			<-done
			return result, err
		},
	}
}

func fetchDate() (string, error) {
	fmt.Println("* Starting fetching data")
	ticker := time.NewTicker(500 * time.Millisecond)
	go func() {
		for range ticker.C {
			fmt.Print(".")
		}
	}()
	time.Sleep(time.Second * 5)
	ticker.Stop()
	fmt.Println()
	fmt.Println("* Finished fetching data.")
	return "Result", nil
}

func main() {

	fmt.Println("* Start")
	time.Sleep(time.Second * 1)
	fmt.Println("* Waiting for fetching data:")
	result, err := Async(fetchDate).Await()

	if err != nil {
		fmt.Printf("Error: %s\n", err)
	} else {
		fmt.Printf("Success: %s\n", result)
	}

}
