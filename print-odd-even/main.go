package main

import (
	"fmt"
)


func main(){
	n := 500
	sig := make(chan bool)
	done := make(chan bool, 2)
	go printOdd(n, sig,done)
	sig <- true
	go printEven(n, sig, done)
	<-done
	<-done
	close(done)
	close(sig)
	
}

func printEven(n int, sig, done chan bool){
	for i :=0; i <=n ; i++ {
		<- sig
		if i % 2 == 0 {
			fmt.Println(i)
		}
		if i == n {
			break
		}
		sig <- true
	}
	done <- true
}

func printOdd(n int, sig,done chan bool){
	for i :=0; i <=n ; i++ {
		<- sig
		if i % 2 != 0 {
			fmt.Println(i)
		}
		sig <- true
	}
	done <- true
}