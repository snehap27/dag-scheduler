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
