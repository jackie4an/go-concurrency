semaphore = integer
1. operations: ONLY inc +1 or dec -1
2. if val < 0: thread blocks and can't continue until another thread inc +1
3. if thread inc +1 and there is waiting threads, one of waiting unblocks

value:
- positive: number threads that can run without blocking
- negative: number of blocked and waiting threads
- zero: no threads waiting, next decrement thread will block

basic semaphore is buffered channel
```go
sem := make(chan struct{}, i)
<-sem               // inc/signal
sem <- struct{}{}   // dec/wait
```

