# Go-Lang Context
[https://docs.google.com/presentation/d/1WhJvRpKPWq7LY9P6fMN93vkjKa1bJwBQebbieKdefPw/edit?slide=id.p#slide=id.p](https://docs.google.com/presentation/d/1WhJvRpKPWq7LY9P6fMN93vkjKa1bJwBQebbieKdefPw/edit?slide=id.p#slide=id.p)


---

# My Learning Curve
1. [https://github.com/RIOKOWI/pzn-belajar-golang-dasar](https://github.com/RIOKOWI/pzn-belajar-golang-dasar)
2. [https://github.com/RIOKOWI/pzn-belajar-golang-standard-library](https://github.com/RIOKOWI/pzn-belajar-golang-standard-library)
3. [https://github.com/RIOKOWI/go-say-hello](https://github.com/RIOKOWI/go-say-hello)
4. [https://github.com/RIOKOWI/pzn-belajar-golang-modules](https://github.com/RIOKOWI/pzn-belajar-golang-modules)
5. [https://github.com/RIOKOWI/pzn-belajar-golang-unit-test](https://github.com/RIOKOWI/pzn-belajar-golang-unit-test)
6. [https://github.com/RIOKOWI/pzn-belajar-golang-goroutines](https://github.com/RIOKOWI/pzn-belajar-golang-goroutines)
7. [https://github.com/RIOKOWI/pzn-belajar-golang-context](https://github.com/RIOKOWI/pzn-belajar-golang-context)
8. [https://github.com/RIOKOWI/pzn-belajar-golang-database-mysql](https://github.com/RIOKOWI/pzn-belajar-golang-database-mysql)
9. [https://github.com/RIOKOWI/pzn-belajar-golang-embed](https://github.com/RIOKOWI/pzn-belajar-golang-embed)
10. [https://github.com/RIOKOWI/pzn-belajar-golang-web](https://github.com/RIOKOWI/pzn-belajar-golang-web)
11. [https://github.com/RIOKOWI/pzn-belajar-golang-http-router](https://github.com/RIOKOWI/pzn-belajar-golang-http-router)
12. [https://github.com/RIOKOWI/pzn-belajar-golang-json](https://github.com/RIOKOWI/pzn-belajar-golang-json)
13. [https://github.com/RIOKOWI/pzn-belajar-golang-restful-api](https://github.com/RIOKOWI/pzn-belajar-golang-restful-api)
14. [https://github.com/RIOKOWI/pzn-belajar-golang-dependency-injection](https://github.com/RIOKOWI/pzn-belajar-golang-dependency-injection)
15. [https://github.com/RIOKOWI/pzn-belajar-golang-logging](https://github.com/RIOKOWI/pzn-belajar-golang-logging)
16. [https://github.com/RIOKOWI/pzn-belajar-golang-generics](https://github.com/RIOKOWI/pzn-belajar-golang-generics)
17. [https://github.com/RIOKOWI/pzn-belajar-golang-database-migration](https://github.com/RIOKOWI/pzn-belajar-golang-database-migration)
18. [https://github.com/RIOKOWI/pzn-belajar-golang-validation](https://github.com/RIOKOWI/pzn-belajar-golang-validation)
19. [https://github.com/RIOKOWI/pzn-belajar-golang-viper](https://github.com/RIOKOWI/pzn-belajar-golang-viper)
20. [https://github.com/RIOKOWI/pzn-belajar-golang-fiber](https://github.com/RIOKOWI/pzn-belajar-golang-fiber)
21. [https://github.com/RIOKOWI/pzn-belajar-golang-gorm](https://github.com/RIOKOWI/pzn-belajar-golang-gorm)
22. [https://github.com/RIOKOWI/pzn-belajar-golang-redis](https://github.com/RIOKOWI/pzn-belajar-golang-redis)


---



# Pengenalan Context
## Pengenalan Context
- Context merupakan sebuah data yang membawa value, sinyal cancel, sinyal timeout dan sinyal deadline
- Context biasanya dibuat per request (misal setiap ada request masuk ke server web melalui http request)
- Context digunakan untuk mempermudah kita meneruskan value, dan sinyal antar proses


## Kenapa Context Perlu Dipelajari?
- Context di Golang biasa digunakan untuk mengirim data request atau sinyal ke proses lain
- Dengan menggunakan context, ketika kita ingin membatalkan semua proses, kita cukup mengirim sinyal ke context, maka secara otomatis semua proses akan dibatalkan
- Hampir semua bagian di Golang memanfaatkan context, seperti database, http server, http client, dan lain-lain
- Bahkan di Google sendiri, ketika menggunakan Golang, context wajib digunakan dan selalu dikirim ke setiap function yang dikirim


## Cara Kerja Context
- [https://docs.google.com/presentation/d/1WhJvRpKPWq7LY9P6fMN93vkjKa1bJwBQebbieKdefPw/edit?slide=id.gba36251cad_0_307#slide=id.gba36251cad_0_307](https://docs.google.com/presentation/d/1WhJvRpKPWq7LY9P6fMN93vkjKa1bJwBQebbieKdefPw/edit?slide=id.gba36251cad_0_307#slide=id.gba36251cad_0_307)


## Package Context
- Context direpresentasikan di dalam sebuah interface Context
- interface Context terdapat dalam package context
- [https://golang.org/pkg/context/](https://golang.org/pkg/context/)

## Interface Context
```go
type Context interface {
	Deadline() (deadline time.Time, ok bool)

	Done() <-chan struct{}

	Err() error

	Value(key any) any
}
```

# Membuat Context
## Membuat Context

- Karena Context adalah sebuah interface, untuk membuat context kita butuh sebuah struct yang sesuai dengan kontrak interface Context
- Namun kita tidak perlu membuatnya secara manual
- Di Golang package context terdapat function yang bisa kita gunakan untuk membuat Context


## Function Membuat Context
| Function | Keterangan |
|---|---|
| `context.Background()` | Membuat context kosong. Tidak pernah dibatalkan, tidak pernah timeout, dan tidak memiliki value apa pun. Biasanya digunakan di main function, test, atau sebagai awal proses request. |
| `context.TODO()` | Membuat context kosong seperti `Background()`, tetapi biasanya digunakan ketika belum jelas context apa yang ingin digunakan. |


contoh di file :
- [tests\context_test.go](tests\context_test.go)

---


# Parent dan Child Context
## Parent dan Child Context
- Context menganut konsep parent dan child
- Artinya, saat kita membuat context, kita bisa membuat child context dari context yang sudah ada
- Parent context bisa memiliki banyak child, namun child hanya bisa memiliki satu parent context
- Konsep ini mirip dengan pewarisan di pemrograman berorientasi object


## Diagram Parent dan Child Context
- [https://docs.google.com/presentation/d/1WhJvRpKPWq7LY9P6fMN93vkjKa1bJwBQebbieKdefPw/edit?slide=id.gba36251cad_0_350#slide=id.gba36251cad_0_350](https://docs.google.com/presentation/d/1WhJvRpKPWq7LY9P6fMN93vkjKa1bJwBQebbieKdefPw/edit?slide=id.gba36251cad_0_350#slide=id.gba36251cad_0_350)

## Hubungan Antara Parent dan Child Context
- Parent dan Child context akan selalu terhubung
- Saat nanti kita melakukan misal pembatalan context A, maka semua child dan sub child dari context A akan ikut dibatalkan
- Namun jika misal kita membatalkan context B, hanya context B dan semua child dan sub child nya yang dibatalkan, parent context B tidak akan ikut dibatalkan
- Begitu juga nanti saat kita menyisipkan data ke dalam context A, semua child dan sub child nya bisa mendapatkan data tersebut
- Namun jika kita menyisipkan data di context B, hanya context B dan semua child dan sub child nya yang mendapat data, parent context B tidak akan mendapat data


## Immutable
- Context merupakan object yang Immutable, artinya setelah Context dibuat, dia tidak bisa diubah lagi
- Ketika kita menambahkan value ke dalam context, atau menambahkan pengaturan timeout dan yang lainnya, secara otomatis akan membentuk child context baru, bukan merubah context tersebut


## Cara Membuat Child Context
- Cara membuat child context ada banyak caranya, yang akan kita bahas di materi-materi selanjutnya



---


# Context With Value
## Context With Value

- Pada saat awal membuat context, context tidak memiliki value
- Kita bisa menambah sebuah value dengan data Pair (key - value) ke dalam context
- Saat kita menambah value ke context, secara otomatis akan tercipta child context baru, artinya original context nya tidak akan berubah sama sekali
- Untuk membuat menambahkan value ke context, kita bisa menggunakan function context.WithValue(parent, key, value)


contoh di file :
- [tests\context_test.go](tests\context_test.go)


---


# Context With Cancel
## Context With Cancel


- Selain menambahkan value ke context, kita juga bisa menambahkan sinyal cancel ke context
Kapan sinyal cancel diperlukan dalam context?
- Biasanya ketika kita butuh menjalankan proses lain, dan kita ingin bisa memberi sinyal cancel ke proses tersebut
- Biasanya proses ini berupa goroutine yang berbeda, sehingga dengan mudah jika kita ingin membatalkan eksekusi goroutine, kita bisa mengirim sinyal cancel ke context nya
- Namun ingat, goroutine yang menggunakan context, tetap harus melakukan pengecekan terhadap context nya, jika tidak, tidak ada gunanya
- Untuk membuat context dengan cancel signal, kita bisa menggunakan function context.WithCancel(parent)

contoh di file :
- [tests\context_test.go](tests\context_test.go)


---



# Context With Timeout
## Context With Timeout


- Selain menambahkan value ke context, dan juga sinyal cancel, kita juga bisa menambahkan sinyal cancel ke context secara otomatis dengan menggunakan pengaturan timeout
- Dengan menggunakan pengaturan timeout, kita tidak perlu melakukan eksekusi cancel secara manual, cancel akan otomatis di eksekusi jika waktu timeout sudah terlewati
- Penggunaan context dengan timeout sangat cocok ketika misal kita melakukan query ke database atau http api, namun ingin menentukan batas maksimal timeout nya
- Untuk membuat context dengan cancel signal secara otomatis menggunakan timeout, kita bisa menggunakan function context.WithTimeout(parent, duration)



contoh di file :
- [tests\context_test.go](tests\context_test.go)


---



# Context With Deadline
## Context With Deadline

- Selain menggunakan timeout untuk melakukan cancel secara otomatis, kita juga bisa menggunakan deadline
- Pengaturan deadline sedikit berbeda dengan timeout, jika timeout kita beri waktu dari sekarang, kalo deadline ditentukan kapan waktu timeout nya, misal jam 12 siang hari ini
- Untuk membuat context dengan cancel signal secara otomatis menggunakan deadline, kita bisa menggunakan function context.WithDeadline(parent, time)


contoh di file :
- [tests\context_test.go](tests\context_test.go)


---