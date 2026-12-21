# TaskFlow — Go DAG Task Scheduler

A lightweight workflow scheduler written in Go that executes tasks according to their dependencies, runs independent tasks concurrently, and handles task failures through dependency-aware failure propagation.

## Overview

TaskFlow models workflows as Directed Acyclic Graphs (DAGs).

Each task can depend on other tasks, and a task becomes eligible for execution only after all its dependencies have completed successfully.

For example:

```text
       A
      / \
     B   C
      \ /
       D
```

- A executes first.
- B and C can execute concurrently after A succeeds.
- D executes only after both B and C succeed.

## Features

- **DAG-based execution:** Tasks execute in dependency order.
- **Graph validation:** Rejects empty task lists, duplicate IDs, missing dependencies, self-dependencies, duplicate dependencies, and cyclic graphs.
- **Concurrent execution:** Independent tasks execute concurrently using goroutines.
- **Bounded concurrency:** Limits the number of simultaneously executing tasks.
- **Channel-based communication:** Workers report task completion and errors through Go channels.
- **Task state tracking:** Tracks Pending, Running, Success, Failed, Skipped, and Cancelled states.
- **Failure propagation:** Failed tasks cause their pending downstream dependents to be skipped.
- **Workflow error reporting:** Returns an error when task execution fails.
- **Automated tests:** Includes tests for validation, successful execution, cycle detection, and failure propagation.

## Tech Stack

- Go
- Goroutines
- Channels
- WaitGroups
- Go testing package

## Getting Started

### Prerequisites

- Go installed on your machine.
- Git.

### Clone the repository

```bash
git clone https://github.com/snehap27/dag-scheduler.git
cd dag-scheduler
```

### Run the scheduler

```bash
go run .
```

### Run tests

```bash
go test ./...
```

### Run tests with the race detector

```bash
go test -race ./...
```

### Run static analysis

```bash
go vet ./...
```

## Current Scope

The current implementation is a single-process scheduler with concurrent task execution using predefined Go functions.

The scheduler currently demonstrates core DAG execution, dependency resolution, concurrency control, validation, and failure handling.

## Planned Improvements

- Retry policies for failed tasks.
- Context-based cancellation and execution timeouts.
- Graceful shutdown.
- PostgreSQL persistence for workflows and execution history.
- REST API for workflow submission and status retrieval.
- React dashboard for monitoring task execution.
- Docker-based deployment.
- Potential distributed worker execution.

## Learning Goals

This project explores practical backend and systems concepts, including:

- Directed Acyclic Graphs and topological sorting.
- Concurrent programming in Go.
- Goroutines and channels.
- Worker pool design.
- Synchronization and race-condition prevention.
- Dependency resolution and failure propagation.
- Backend workflow orchestration.
# Go DAG Task Scheduler

A lightweight task scheduler written in Go that executes tasks according
to their dependencies using a Directed Acyclic Graph (DAG).

The scheduler ensures that a task runs only after all its dependencies
have completed successfully. Independent tasks can run concurrently,
subject to a configurable worker limit.

## Features

-   **Dependency-based execution:** Tasks are scheduled only when all
    their dependencies are complete.
-   **Bounded concurrency:** Configure the maximum number of tasks that
    can execute at the same time.
-   **Concurrent task execution:** Independent ready tasks can run in
    separate goroutines.
-   **Graph validation:**
    -   Rejects duplicate task IDs.
    -   Rejects dependencies that refer to unknown tasks.
    -   Rejects self-dependencies.
    -   Rejects duplicate dependencies for a task.
    -   Detects cycles before executing tasks.
-   **Failure handling:** If a task fails, the scheduler stops launching
    new tasks and waits for already-running tasks to finish.
-   **Dependency failure propagation:** Pending downstream tasks are
    marked as `Skipped`.
-   **Task states:** Tracks tasks as `Pending`, `Running`, `Success`,
    `Failed`, `Skipped`, or `Cancelled`.

## How It Works

Each task has: - A unique ID. - A list of dependencies --- the task IDs
that must finish before it can run. - An action --- a function that
performs the task's work and returns an error if it fails.

The scheduler builds a graph from the dependency lists. It uses
**topological sorting (Kahn's algorithm)** to detect cycles and validate
that the graph can be ordered.

At runtime, it maintains a ready queue containing tasks whose
dependencies have all completed. It launches tasks from this queue while
worker capacity is available. Completed tasks are reported back through
a channel, and the scheduler updates the states of their dependents.

## Example Dependency Graph

``` text
    A
   / \\
  B   C
   \\ /
    D

E, F and G are independent tasks.
```

In this example: - `A` must finish before `B` and `C` can start. - `D`
waits for both `B` and `C`. - `E`, `F`, and `G` have no dependencies and
can run independently.

The actual execution order may vary because tasks run concurrently.

## Run Locally

You need Go installed.

1.  Clone the repository:

    ``` bash
    git clone https://github.com/snehap27/dag-scheduler
    cd dag-scheduler
    ```

2.  Run the program:

    ``` bash
    go run main.go
    ```

If the project is organized as a Go module, you can also run:

``` bash
go run .
```

## Configuration

The maximum number of concurrent tasks is controlled by `maxWorkers` in
`main.go`:

``` go
maxWorkers := 2
```

Change this value to adjust the concurrency limit.

Tasks and their dependencies are currently defined in `main.go`. Each
task's action has the signature:

``` go
Action func() error
```

Return `nil` when the task succeeds and a non-nil error when it fails.

## Current Scope

This is an educational project focused on understanding: - DAGs and
topological sorting. - Goroutines and channels. - Bounded concurrency. -
Dependency scheduling. - Error handling and task lifecycle management.

The current implementation uses an in-memory task graph and task
definitions in code. Persistent queues, distributed execution, retries,
and a dynamic task-submission API are not part of the current
implementation.

## Project Status

The scheduler currently supports validation, cycle detection, bounded
concurrent execution, task-state tracking, and failure propagation. It
is being developed incrementally, with additional scheduler capabilities
planned.
