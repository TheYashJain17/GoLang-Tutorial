package main

import (
	"context"
	"fmt"
	"time"
)

func main() {

	// Where context timeout can be useful :-

	/*

		1. When your HTTP request is stuck.
		2. When doing db operation because it can take a lot of time.
		3. Using External Services And that are not responding.

		And there could be many more.

		So here comes the role of context which helps us in all these things , it will help us to timeout the request if something wrong happens.

	*/

	//Now lets create a context to understand things better

	ctx, cancel := context.WithTimeout(context.Background(), 450*time.Millisecond)

	defer cancel()

	go slowWork(ctx)

	<-ctx.Done()

	fmt.Println("main: context ended", ctx.Err())

}

func slowWork(ctx context.Context) {

	select {

	case <-time.After(700 * time.Millisecond):

		return
	case <-ctx.Done():
		return

	}

}
