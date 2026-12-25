package tests

import (
	"context"
	"fmt"
	"runtime"
	"testing"
	"time"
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


// CONTEXT WITH VALUE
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


// CONTEXT CANCEL

func CreateCounter(ctx context.Context) chan int { // membuat func dengan param context yang mengembalikan intger dari channel
	destination := make(chan int) // membuat channel

	go func ()  { // membuat go routine
		defer close(destination) // tutup goo routine setelah selesai
		counter := 1 // set value awal counter
		for { // perulangan tanpa henti
			select { // kondisi select
			case <- ctx.Done(): // case jika menerima sinyal cancel() perulangan akan berhenti
				return
			default: // jika gak nerima sinyal cancel
				destination <- counter // lanjutkan terus isi value dan increment data ke channel
				counter++
				time.Sleep(1 * time.Second) // simulasi slow
			}
		}
	}()

	return destination // kembalikan nilai dari channel
}


func TestCancel(t *testing.T) {
	fmt.Println("B Total Goroutine", runtime.NumGoroutine()) // jumlah go routine before
	parent := context.Background() // membuat object parent context
	ctx, cancel := context.WithCancel(parent) // membuat variabel untuk kirim sinyal cancel dari child ke parent

	destination := CreateCounter(ctx) // menerima dan meneruskan sinyal cancel ke function untuk hentikan perulangan
	for n := range destination { // iterasi jumlah chennel yang ada
		fmt.Println("Counter ", n) // tampilkan jumlah value nya
		if n == 10 { // jika counter nya sudah 10
			break; // hentikan 
		}
	}
	cancel() // kirim sinyal cancel ke param

	time.Sleep(2 * time.Second) // nungguin 2 detik sampe proses selesai

	fmt.Println("A Total Goroutine", runtime.NumGoroutine()) // jumlah go routine after
}


// BEFORE CANCEL SIGNAL
// Running tool: C:\Program Files\Go\bin\go.exe test -test.fullpath=true -timeout 30s -run ^TestCounterCancel$ pzn-belajar-golang-context/tests

// === RUN   TestCounterCancel
// B Total Goroutine 2
// Counter  1
// Counter  2
// Counter  3
// Counter  4
// Counter  5
// Counter  6
// Counter  7
// Counter  8
// Counter  9
// Counter  10
// A Total Goroutine 3 {go routine leak karna perulangan tak henti henti}
// --- PASS: TestCounterCancel (0.00s)
// PASS
// ok      pzn-belajar-golang-context/tests        1.853s



// AFTER CANCEL SIGNAL
// Running tool: C:\Program Files\Go\bin\go.exe test -test.fullpath=true -timeout 30s -run ^TestCounterCancel$ pzn-belajar-golang-context/tests

// === RUN   TestCounterCancel
// B Total Goroutine 2
// Counter  1
// Counter  2
// Counter  3
// Counter  4
// Counter  5
// Counter  6
// Counter  7
// Counter  8
// Counter  9
// Counter  10
// A Total Goroutine 2
// --- PASS: TestCounterCancel (2.00s)
// PASS
// ok      pzn-belajar-golang-context/tests        2.846s


// CONTEXT TIMEOUT
func TestTimeOut(t *testing.T) {
	fmt.Println("B Total Goroutine", runtime.NumGoroutine()) // jumlah go routine before
	parent := context.Background() // membuat object parent context
	ctx, cancel := context.WithTimeout(parent, 5 * time.Second) // membuat variabel untuk kirim sinyal cancel dari child ke parent, dengan set waktu timeout yang sudah di tentukan

	defer cancel() // kirim sinyal cancel setelah waktu timeout/semua func di jalankan

	destination := CreateCounter(ctx) // menerima dan meneruskan sinyal cancel ke function untuk hentikan perulangan
	for n := range destination { // iterasi jumlah chennel yang ada
		fmt.Println("Counter ", n) // tampilkan jumlah value nya
	}

	fmt.Println("A Total Goroutine", runtime.NumGoroutine()) // jumlah go routine after
}

// Running tool: C:\Program Files\Go\bin\go.exe test -test.fullpath=true -timeout 30s -run ^TestTimeOut$ pzn-belajar-golang-context/tests

// === RUN   TestTimeOut
// B Total Goroutine 2
// Counter  1
// Counter  2
// Counter  3
// Counter  4
// Counter  5
// A Total Goroutine 2
// --- PASS: TestTimeOut (5.00s)
// PASS
// ok      pzn-belajar-golang-context/tests        5.891s


// CONTEXT DEADLINE
func TestDeadline(t *testing.T) {
	fmt.Println("B Total Goroutine", runtime.NumGoroutine()) // jumlah go routine before
	parent := context.Background() // membuat object parent context
	ctx, cancel := context.WithDeadline(parent, time.Now().Add(5 * time.Second)) // membuat variabel untuk kirim sinyal cancel dari child ke parent, dengan deadline waktu saat ini + 5 detik lagi

	defer cancel() // kirim sinyal cancel setelah waktu timeout/semua func di jalankan

	destination := CreateCounter(ctx) // menerima dan meneruskan sinyal cancel ke function untuk hentikan perulangan
	for n := range destination { // iterasi jumlah chennel yang ada
		fmt.Println("Counter ", n) // tampilkan jumlah value nya
	}

	fmt.Println("A Total Goroutine", runtime.NumGoroutine()) // jumlah go routine after
}

// Running tool: C:\Program Files\Go\bin\go.exe test -test.fullpath=true -timeout 30s -run ^TestDeadline$ pzn-belajar-golang-context/tests

// === RUN   TestDeadline
// B Total Goroutine 2
// Counter  1
// Counter  2
// Counter  3
// Counter  4
// Counter  5
// A Total Goroutine 2
// --- PASS: TestDeadline (5.00s)
// PASS
// ok      pzn-belajar-golang-context/tests        6.187s