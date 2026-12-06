# Arrays & Slices in Go (Under the Hood)

## Arrays vs. Slices
| Feature | Array (`[3]int`) | Slice (`[]int`) |
| :--- | :--- | :--- |
| **Size** | Fixed at compile time | Dynamic (can grow with `append`) |
| **Passed to functions** | By value (copies the entire array) | Copies the 24-byte header (shares the backing array) |
| **Usage** | Rare | 99% of Go code |

---

## 1. What a Slice Actually Is in Memory
A slice does **not** hold your data directly. Under the hood, a slice is a tiny 3-field struct (**24 bytes** on a 64-bit machine) called a **slice header**:

* **`ptr` (Pointer):** The RAM address of the first element in an underlying fixed-size array.
* **`len` (Length):** How many elements are currently in the slice.
* **`cap` (Capacity):** How many elements the underlying array can hold (starting from `ptr`) before it runs out of room.

When you write `ans := nums`, Go does **not** copy the `[1, 2, 3, 4]` array. It only copies that 24-byte header. Both `nums` and `ans` now point to the **exact same backing array in RAM**—so modifying `ans[i]` overwrites `nums[i]`.

---

## 2. Contiguous Memory & How `append()` Allocates
A slice's backing array lives in **contiguous memory**—every element sits right next to the previous one in RAM. This makes looping fast for the CPU cache, but it means you can't just expand an array in-place because other variables might occupy the adjacent RAM.

Here is what `append()` actually does under the hood:
* **If `len < cap`:** There is spare reserved space in the backing array. Go drops the new element into the next slot and increments `len` by 1. No new allocation happens.
* **If `len == cap`:** The backing array is full. Go:
  1. Allocates a **brand-new, larger array** elsewhere in RAM (roughly **2x** the old capacity for small slices).
  2. **Copies** all existing elements to the new array.
  3. Adds the new element.
  4. Returns a **new slice header** pointing to the new RAM address. (The old array is cleaned up by the garbage collector.)

> **Performance Tip:** `make([]int, 0, 1000)` pre-allocates `cap = 1000` with `len = 0`. If you know roughly how many items you'll append, pre-allocating avoids multiple expensive alloc-and-copy cycles.  
> *(Note: `make([]int, 10)` sets both `len = 10` and `cap = 10`, pre-filling it with ten `0`s.)*

---

## 3. The Two Classic Slice Traps

### Trap 1: Unintended Mutation
Assigning `ans := nums` or sub-slicing `sub := nums[1:3]` shares the same backing array. To get a truly independent copy in its own RAM, allocate and copy:

```go
ans := make([]int, len(nums))
copy(ans, nums)
```

### Trap 2: The `append()` Aliasing Trap
Never do `b := append(a, 99)` if you plan to keep using `a`. If `a` had spare capacity (`len < cap`), `b` and `a` still share the same backing array, so appending to `b` can silently overwrite data in `a`.

**Rule:** Always assign append back to the same slice: `a = append(a, 99)`.

## 4. Quick Syntax Reference

```go
// Sub-slicing (inclusive of low, exclusive of high)
nums := []int{10, 20, 30, 40, 50}
mid := nums[1:4] // [20, 30, 40]

// Convert fixed array to slice
var arr [2]string
s := arr[:]

// Append one slice to another using spread (...)
a := []int{1, 2}
b := []int{3, 4}
a = append(a, b...) // [1, 2, 3, 4]

// 2D Slice (for matrices/grids)
grid := make([][]int, rows)
for i := range grid {
    grid[i] = make([]int, cols)
}
```
