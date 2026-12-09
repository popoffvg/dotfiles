# Patterns

One row per pattern. **Signals** are what you see in the code. **Shape** is how the piece looks inside, in the notation the map uses. **Questions** are what the pattern always raises; each one needs an answer from the code or an open question in the map.

| Pattern | Signals | Shape | Questions |
|---|---|---|---|
| state machine | a status or phase field, an enum of states, a `switch` on the state, guarded updates | `[A] --event--> [B]` | What does a restart find in each state? Which states are terminal? Can a terminal state come back? Who sets each transition? |
| workflow | one driver runs ordered steps, step records, retries per step, compensation | `step1 -> step2 -> step3` | What happens when a step fails in the middle? Can the run resume, and from which step? Which steps are safe to repeat? |
| command | one handler takes input, checks a guard, changes state once, returns a result: a POST, a CLI subcommand, an RPC | `Cmd(input) -> guard -> effect -> result` | Is it idempotent? What does a second call with the same input do? Who calls it? |
| event log | append-only table or stream, offsets, an outbox, an audit trail, projections built from it | `append(Event)`; `readers: A, B` | Who reads it, and from which offset? Can a reader replay it? What is the retention? Is the order guaranteed? |
| queue and worker | a job table, a channel, a broker topic with one consumer group, ack or visibility timeout | `producer --sends Job--> queue --> worker` | Is delivery at-least-once? What does the worker do with a job that always fails? Does the order matter? |
| scheduler | cron, a ticker, a delayed job, a timeout | `every <period> -> work` | Who owns the job? What happens when a run is still active at the next tick? What happens after downtime? |
| reconcile loop | a loop that reads the desired state and the actual state and acts on the difference: a controller, a sync job | `desired vs actual -> act` | Where is the desired state? Is each action safe to repeat? What stops a loop that never converges? |
| store | a table, a bucket, a folder of files that one piece owns | `owner --writes X--> store` | Who writes it? Who reads it? Is it the source of truth? What does a backup restore bring back? |
| cache | a copy of data from a store, a TTL, an invalidation call | `source -> cache (ttl)` | What is the source of truth? When does the copy go stale? Who invalidates it? |
| gateway | a client of an external system: an SDK, an HTTP client, a webhook receiver | `us --calls Op--> external` | What are the timeout and the retry? Is the remote call idempotent? What does the system do when the external system is down? |
| lease | a lock, an owner field with an expiry, leader election | `owner holds until <expiry>` | What happens when the owner dies? Who can break the lease? Can two owners act at the same time? |
| plain | none of the above | the responsibility in one sentence | Why does no pattern fit? |

## Pick the pattern

- Choose by behavior, not by name. An `OrderService` with a status enum and guarded updates is a state machine.
- A workflow with compensation steps is a saga. Write `workflow (saga)`.
- A broker topic with many consumer groups is an event log. With one consumer group it is a queue.
- A store that another piece reads as a fast copy is a cache, not a second store.
