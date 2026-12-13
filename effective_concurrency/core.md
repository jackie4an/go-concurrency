## Thread state 
![thread state diagram](./thread-state.png) 
- goroutine created -> ready
- scheduled -> running
- running -> one of (scheduled, finish, blocked)
- blocked -> ready

## Atomicity, race, deadlocks and starvation
- race condition: result depends on the sequence or the timing of concurrent executions
- data race: form of race condition where following occures:
    - concurrent access to shared memory location
    - at least one of threads writes 
    - no locks or any sync to coordinate ordering
- atomicity: sequence of operations where either none of them happen, or all of them
happen
- critical section: protected section in which only one thread can make modifications
to a shared resourse
- starvation: situation in which a process is denied access to a resource for a long
time or indefinitely
- livelock: none of the processes are blocked waiting on another
