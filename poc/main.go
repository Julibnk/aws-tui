package main

import (
	"fmt"
	"io"
	"time"

	// "time"

	// "io"
	"os/exec"
	// "time"
)

func main() {

	LogsTail()
}
func LogsTail() {
	// var err error
	// var pipe io.ReadCloser

	// timer := time.NewTimer(2 * time.Second)
	// time.Sleep(2 * time.Second)

	fmt.Println("hello")
	cmd := exec.Command(
		"aws",
		"logs",
		"tail",
		"/ecs/API-FEDO-TASK",
		"--color",
		"on",
		"--format",
		"short",
		"--follow",
		"--profile",
		"fedo")
	fmt.Println("hello")

	// p := []byte{}
	// cmd.Stdout = os.Stdout
	// cmd.Stderr = os.Stderr
	reader, _ := cmd.StdoutPipe()

	cmd.Start()

	ticker := time.NewTicker(500 * time.Millisecond)
	done := make(chan bool)
	go func() {
		for {
			select {
			case <-done:
				return
			case t := <-ticker.C:
				b, _ := io.ReadAll(reader)
				fmt.Println(string(b))
				fmt.Println("Tick at", t)
			}
		}
	}()

	time.Sleep(1600 * time.Millisecond)
	ticker.Stop()
	done <- true
	fmt.Println("Ticker stopped")

	cmd.Wait()
	// timer := time.NewTimer(2 * time.Second)
	// time.Sleep(2 * time.Second)

	reader.Close()

	// p, err = cmd.CombinedOutput()
	// pipe, err = cmd.StdoutPipe()
	// if err != nil {
	// 	fmt.Println(err.Error())
	// 	return
	// }
	//
	// // err = cmd.Start()
	// if err != nil {
	// 	fmt.Println(err.Error())
	// 	return
	// }
	// // pipe.Read(p)
	// fmt.Println(string(p))
	// cmd.Wait()
	// pipe.Read(p)
	// fmt.Println(string(p))

}

// aws logs tail "/ecs/API-FEDO-TASK" --color on --format short --follow   --profile   fedo
