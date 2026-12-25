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



func TestContextWValue(t *testing.T){
	ctxA := context.Background()

	ctxB := context.WithValue(ctxA, "b", "B") // ctxb child dari parent ctxA
	ctxC := context.WithValue(ctxA, "c", "C") // ctxc child dari parent ctxA

	ctxD := context.WithValue(ctxB, "d", "D") // ctxD child dari parent ctxB
	ctxE := context.WithValue(ctxB, "e", "E") // ctxE child dari parent ctxB
	
	ctxF := context.WithValue(ctxC, "f", "F") // ctxF child dari parent ctxC


	fmt.Println(ctxA)
	fmt.Println(ctxB)
	fmt.Println(ctxC)
	fmt.Println(ctxD)
	fmt.Println(ctxE)
	fmt.Println(ctxF)

	fmt.Println(ctxF.Value("f")) // ambil key f dapet karna memang ada/di child yang sama
	fmt.Println(ctxF.Value("c")) // ambil key c dapet karna memang ada/di parent yang sama
	fmt.Println(ctxF.Value("b")) // ambil key b ga dapet karna beda parent
	fmt.Println(ctxA.Value("f")) // ambil key f ga dapet karna child f punya parent c, bawah(child) boleh ambil atas(parent) sedangkan atas(parent) tidak bisa ambil bawah(child)


}



// Running tool: C:\Program Files\Go\bin\go.exe test -test.fullpath=true -timeout 30s -run ^TestContextWValue$ pzn-belajar-golang-context/tests

// === RUN   TestContextWValue
// context.Background
// context.Background.WithValue(b, B)
// context.Background.WithValue(c, C)
// context.Background.WithValue(b, B).WithValue(d, D)
// context.Background.WithValue(b, B).WithValue(e, E)
// context.Background.WithValue(c, C).WithValue(f, F)
// F
// C
// <nil>
// <nil>
// --- PASS: TestContextWValue (0.00s)
// PASS
// ok      pzn-belajar-golang-context/tests        0.838s