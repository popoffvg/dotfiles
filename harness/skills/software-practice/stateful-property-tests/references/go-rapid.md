# Go and rapid: a task queue, before and after

A queue admits tasks in order. A caller publishes a ticket, waits, and takes a slot. A caller can die at any time.

## Before: the logic is written again in the test

A test helper wrote again what the production code does with each change:

```go
func applyChangesToFolder(folder QueueFolder, task string, changes []QueueChange) QueueFolder {
	for _, e := range changes {
		switch e := e.(type) {
		case TakeSlot:
			folder.Tickets = slices.DeleteFunc(slices.Clone(folder.Tickets), func(t Ticket) bool { return t.Name == task })
			folder.Slots = append(slices.Clone(folder.Slots), GatedTask{Slot: e.N, AdmittedAt: time.Now(), TaskDir: task})
		// five more cases, one per change
		}
	}
	return folder
}
```

The production `applyQueueChanges` handled `TakeSlot` with a file lock only. The launcher wrote the task into the slot later, outside the queue lock. So production had a state that the copy could not show: a taken slot with no task. No test compared the two, and every property ran on the copy.

Two state machines then repeated the same steps around the copy:

```go
func (m *admitMachine) admit(rt *rapid.T) {
	ticket := m.drawLiveTicket(rt)                                     // collect, skip if empty, sample
	before := m.folder
	admission := DecideAdmission(before, ticket, lowLoad)              // the rule only
	m.folder = applyChangesToFolder(before, ticket, admission.Changes) // the copy
	// checks of the change, and checks of the state that belong after every step
}

func (m *tickMachine) tick(rt *rapid.T) {
	task := m.drawSlot(rt, func(GatedTask) bool { return true })       // collect, skip if empty, sample
	before := m.folder
	changes := DecidePauseOrResume(before, task, m.load)               // the rule only
	m.folder = applyChangesToFolder(before, task, changes)             // the copy
	// checks
}
```

## After: one row per command

The command `AdmitTicket` reads, decides, and writes in one locked round, and it writes the task with the slot. The rows call it.

```go
func (run *queueRun) commandRows() map[string]func(*rapid.T) {
	return map[string]func(*rapid.T){
		"AdmitTicket": func(rt *rapid.T) {
			task := drawOrSkip(rt, "live ticket", run.liveTickets(run.memory.read(rt)))
			runCommand(rt, run, func(w world) (Admission, error) { return w.commands.AdmitTicket(task) })
		},
		"EndTask": func(rt *rapid.T) {
			slot := drawOrSkip(rt, "slot", run.memory.read(rt).Slots)
			runCommand(rt, run, func(w world) (any, error) { return nil, w.commands.EndTask(slot.Task) })
		},
		// PublishTicket, SetSlotCount
	}
}

func (run *queueRun) outsideEventRows() map[string]func(*rapid.T) {
	return map[string]func(*rapid.T){
		"caller dies": func(rt *rapid.T) {
			task := drawOrSkip(rt, "live ticket", run.liveTickets(run.memory.read(rt)))
			run.host.dead[task] = true
		},
	}
}
```

### The properties of a change

```go
type change struct {
	before, after Queue
	liveBefore    []TaskID
}

var changeProperties = []struct {
	name  string
	holds func(change) bool
}{
	{"oldest-ticket-first", func(c change) bool {
		return len(c.admitted()) == 0 || slices.Equal(c.admitted(), c.liveBefore[:1])
	}},
	{"slots-within-count", func(c change) bool {
		return len(c.admitted()) == 0 || len(c.after.Slots) <= c.before.SlotCount
	}},
}
```

`admitted()` returns the tasks that got a slot in this change. `slots-within-count` is a property of the change here, because `SetSlotCount` can lower the count below the slots in use.

### The helpers

`world` holds the production `Commands` on one adapter. `world.read` returns the state in its normal form: an empty slice, never `nil`.

```go
func drawOrSkip[V any](rt *rapid.T, label string, fitting []V) V {
	if len(fitting) == 0 {
		rt.Skip("skipped: no " + label)
	}
	return rapid.SampledFrom(fitting).Draw(rt, label)
}

func runCommand[A any](rt *rapid.T, run *queueRun, command func(world) (A, error)) {
	before := run.memory.read(rt)
	liveBefore := run.liveTickets(before)
	memory, memoryErr := command(run.memory)
	disk, diskErr := command(run.disk)
	require.NoError(rt, memoryErr)
	require.NoError(rt, diskErr)
	require.Equal(rt, memory, disk, "disk and memory results differ")
	done := change{before: before, liveBefore: liveBefore, after: run.memory.read(rt)}
	for _, property := range changeProperties {
		require.True(rt, property.holds(done), property.name)
	}
}
```

For a command that can refuse, check that both errors match the same domain error with `errors.Is`, instead of `NoError`.

### The state check

```go
func (run *queueRun) checkState(rt *rapid.T) {
	queue := run.memory.read(rt)
	require.Equal(rt, queue, run.disk.read(rt), "disk and memory state differ")
	for _, property := range stateProperties {
		require.True(rt, property.holds(queue), property.name)
	}
	for _, state := range rareStates {
		if state.holds(run, queue) {
			run.reached[state.name] = true
		}
	}
}
```

### The test, the reach check, and the row check

```go
func TestCommandsKeepTheQueueProperties(t *testing.T) {
	runsReaching := map[string]int{}
	rapid.Check(t, func(rt *rapid.T) {
		run := newQueueRun(t)
		rt.Repeat(run.rows())
		for name := range run.reached {
			runsReaching[name]++
		}
	})
	t.Logf("runs that reach each row and rare state: %v", runsReaching)
	for _, name := range mustReach() {
		require.NotZero(t, runsReaching[name], "no run reaches %q", name)
	}
}

func TestEveryCommandHasARow(t *testing.T) {
	var commands []string
	for i := range reflect.TypeFor[Commands]().NumMethod() {
		commands = append(commands, reflect.TypeFor[Commands]().Method(i).Name)
	}
	rows := slices.Collect(maps.Keys((&queueRun{}).commandRows()))
	require.ElementsMatch(t, commands, rows)
}
```

`rows()` joins both row maps, sets `""` to `checkState`, and wraps each row so that `run.reached[name]` becomes true when the row completes. `mustReach()` returns all row names, all outcome names, and all rare state names. `runCommand` marks the outcome of each answer, for example `run.reached["pressure: paused"] = true`. `reflect` sees exported methods only. Use `*Commands` when the methods have pointer receivers.

### The break point sweep

`breakingFiles` wraps the file writer of the disk adapter. Each write calls `breaks()` first and returns an error when it is true. This queue has file effects only. When a command also sends a signal or starts a process, give the fake host the same counter.

```go
func sweepBreakPoints(t *testing.T, kind breakKind, body func(*testing.T, *breakingFiles)) {
	for breakAt := 0; ; breakAt++ {
		files := &breakingFiles{kind: kind, breakAt: breakAt}
		passed := t.Run(fmt.Sprintf("%s at write %d", kind, breakAt), func(t *testing.T) { body(t, files) })
		if !passed || !files.broke {
			return
		}
	}
}

func (f *breakingFiles) breaks() bool {
	at := f.writes
	f.writes++
	broken := at == f.breakAt || f.kind == dies && at > f.breakAt
	f.broke = f.broke || broken
	return broken
}
```

### Each check finds a different break

| Break in the code | What failed |
| --- | --- |
| The rule ignores an older live ticket | `oldest-ticket-first` |
| The rule ignores the slot count | `slots-within-count` |
| The memory adapter keeps a removed ticket | "disk and memory state differ" |
| `AdmitTicket` takes the slot before it removes the ticket | The sweep only: `no-task-with-ticket-and-slot` |
| No row for `EndTask` | `TestEveryCommandHasARow` |
| The `EndTask` row always skips | The reach check: no run reaches "EndTask" |

## rapid v1.3.0

These facts come from the source and the docs of v1.3.0. Check them again for another version.

- `T.Repeat` sorts the rows by name and prefers the first ones, although the docs say the choice is uniform. With seven rows, the first got 534 picks and the fifth got 300. `SampledFrom` has the same bias, so put the value you want more often first.
- `T.Repeat` runs the `""` row before the first row and after each row that completes, but not after a skip.
- **Call `Skip` before the first `Draw` of the row.** Then rapid picks another row, up to 100 times, and fails the test when all of them skip. After a `Draw`, the skip counts as a rejected step, and many rejected steps end the sequence early without a message. In a test with two rows, one of which skipped after a draw, the average run fell from 33 rows to 9.
- A skipped row still prints its `draw action` line in the failure output. Start each skip message with `skipped:`, so a reader can tell which rows ran.
- A test makes 100 runs of 30 rows on average. `-rapid.checks` and `-rapid.steps` change that. To raise the default of one test package, write `func init() { _ = flag.Set("rapid.checks", "500") }` in it; a flag on the command line still wins. `go test -short` makes 20 runs of 15 rows, so skip the reach check there or raise the numbers.
- Build the whole world inside the `Check` function. rapid calls it again to reproduce and to shrink a failure, and shared state gives "flaky test, can not reproduce a failure". Sort a list that came from a map before you draw from it.
- Draw every random input from rapid. A value from `gofakeit` or `math/rand` does not replay and does not shrink.
- rapid saves a failure in `testdata/rapid/<test>/*.fail` and runs those files first on the next run. The file holds the raw random bits, not the row names. A new or renamed row changes what the bits mean, so the file then replays another sequence or is ignored.
- `require` works with `*rapid.T`. `*rapid.T` has no `TempDir`: use the outer `t.TempDir()`, which returns a new folder on each call.
- For the fake clock, call `rapid.SyncTest(rt, func(rt *rapid.T) { ... })` inside `Check` (Go 1.25 and later). `Check` must get the real `*testing.T`, not a wrapper.
