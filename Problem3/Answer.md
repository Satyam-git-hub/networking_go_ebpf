#  Understanding Go Concurrency with Channels and Goroutines

![alt text](image.png)

Explain what the following code is attempting to do? You can explain by:

1. Explaining how the highlighted constructs work?
2. Giving use-cases of what these constructs could be used for.
3. What is the significance of the for loop with 4 iterations?
4. What is the significance of make(chan func(), 10)?
5. Why is “HERE1” not getting printed?

## 1. How the highlighted constructs work

* **Channel of functions (`chan func()`)**
  A channel is used to send and receive data between goroutines. In this case, instead of sending plain data, the program sends functions (`func()`). Each worker goroutine reads a function from the channel and executes it.

* **Anonymous Goroutines (`go func() { ... }()`)**
  These are background tasks created with the `go` keyword. They run concurrently with the main program. Here, each goroutine continuously reads functions from the channel and executes them.

* **Buffered Channel (`make(chan func(), 10)`)**
  This creates a channel with a capacity of 10. It can hold up to 10 functions without blocking the sender. Once the buffer is full, sending more will block until a worker consumes some tasks.

  In the highlighted construct A channel is Initialized and 4 go routines are created each to listen to the channel and run the function passed in the channel. after creating 4 go routines a function is passed to the channel that prints HERE1
---

## 2. Use-cases for these constructs

* **Worker Pool Pattern**: A fixed number of workers consume tasks from a queue concurrently.
* **Task Parallelism**: Divide tasks (e.g., computations, file processing) across workers.
* **Job Queue System**: Submit jobs (functions) to be executed asynchronously.
* **Event Processing**: Handle events (e.g., logging, metrics) in the background.

---

## 3. Significance of the for loop with 4 iterations

```go
for i := 0; i < 4; i++ {
    go func() {
        for f := range cnp {
            f()
        }
    }()
}
```

* This loop creates **4 worker goroutines**.
* Each worker repeatedly pulls functions from the channel and executes them.
* This design allows up to 4 functions to be executed concurrently.
* The number 4 is arbitrary; in real-world cases it might match the number of CPU cores or a desired concurrency limit.

---

## 4. Significance of `make(chan func(), 10)`

```go
cnp := make(chan func(), 10)
```

* A channel with a buffer size of 10.
* It allows up to 10 function "tasks" to be queued without blocking.
* This prevents the main goroutine from waiting if the workers are busy, until the buffer fills up.
* In practice, this acts like a small job queue.

---

## 5. Why `"HERE1"` is not getting printed

* The function is sent into the channel:

  ```go
  cnp <- func() {
      fmt.Println("HERE1")
  }
  ```
* Workers are waiting to execute functions from the channel.
* However, the **main function exits immediately** after printing "Hello".
* The program terminates before the worker goroutines have a chance to pick up and execute the function.
* To fix this, you would typically use "sync.WaitGroup" or "time.Sleep" to ensure the program waits for the workers to finish.


