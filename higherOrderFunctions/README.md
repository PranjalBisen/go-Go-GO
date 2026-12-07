# Advanced Functions in Go (Under the Hood)

## 1. First-Class & Higher-Order Functions

Functions in Go are values—you can store them in variables, pass them as arguments, or return them.

* **Type = exact signature:** `func(int, int) int` and `func(int) int` are different types.
* **Zero value is `nil`:** Calling an uninitialized function variable panics.
* **Under the hood:** A function value is a pointer to a small runtime struct (`funcval`) holding the code address + any captured closure variables.
* **Currying:** A function that takes or returns another function (commonly used for HTTP middleware).

```go
func multiplyBy(factor int) func(int) int {
	return func(n int) int {
		return n * factor
	}
}

double := multiplyBy(2)
fmt.Println(double(5)) // 10
```

## 2. `defer` (Guaranteed Cleanup)

`defer` runs a function call right before the surrounding function returns (great for closing files, DB connections, or unlocking mutexes).

### The 4 Rules to Remember
1. **LIFO Order (Stack):** Multiple `defer` calls run in reverse order (Last-In, First-Out).
2. **Arguments Snapshot Immediately:** `defer fmt.Println(x)` locks in `x`'s value right then.
3. **Deferred Closures Read Latest Value:** `defer func() { fmt.Println(x) }()` reads `x` at exit time.
4. **Function-Scoped (Loop Trap):** `defer` runs when the function exits, not when a loop iteration ends. Avoid `defer` inside loops—extract the loop body into a helper function instead.

```go
func deferDemo() {
	x := 10
	defer fmt.Println("arg snapshot:", x)      // prints 10
	defer func() { fmt.Println("closure:", x) }() // prints 99 (runs first — LIFO!)
	x = 99
}
```

## 3. Closures & Escape Analysis

A closure is a function that references variables declared outside its own body.

* **Under the hood (Stack vs. Heap):** Normal local variables live on the stack and die when the function returns. When a closure references a local variable (`sum`), Go's escape analysis moves `sum` to the heap so it stays alive.
* **Captured by reference:** Each call to `adder()` allocates its own independent `sum` on the heap.

```go
func adder() func(int) int {
	sum := 0 // escapes to heap
	return func(x int) int {
		sum += x
		return sum
	}
}

a := adder()
b := adder()
fmt.Println(a(5), a(10)) // 5, 15
fmt.Println(b(100))      // 100 (independent from a)
```

> **Tip:** Run `go build -gcflags="-m" main.go` to see Go's compiler print `moved to heap: sum`.
