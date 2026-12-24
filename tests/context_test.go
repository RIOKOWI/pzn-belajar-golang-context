package tests

import (
	"context"
	"fmt"
	"testing"
)

func TestContext(t *testing.T){
	background := context.Background()
	fmt.Println(background)
	
	todo := context.TODO()
	fmt.Println(todo)
}

// Running tool: C:\Program Files\Go\bin\go.exe test -test.fullpath=true -timeout 30s -run ^TestContext$ pzn-belajar-golang-context/tests

// === RUN   TestContext
// context.Background
// context.TODO
// --- PASS: TestContext (0.00s)
// PASS
// ok      pzn-belajar-golang-context/tests        0.850s