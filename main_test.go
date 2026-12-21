package main

import (
	"fmt"
	"sync/atomic"
	"testing"
)

func TestValidateTasksEmpty(t *testing.T) {
	err := validateTasks([]Task{})

	if err == nil {
		t.Fatal("expected error for empty task list")
	}
}

func TestValidateTasksDuplicateID(t *testing.T) {
	task := Task{
		ID:     "A",
		Action: func() error { return nil },
	}

	tasks := []Task{task, task}

	err := validateTasks(tasks)

	if err == nil {
		t.Fatal("expected error for duplicate task IDs")
	}
}

func TestValidateTasksMissingDependency(t *testing.T) {
	tasks := []Task{
		{
			ID:           "A",
			Dependencies: []string{"B"},
			Action:       func() error { return nil },
		},
	}

	err := validateTasks(tasks)

	if err == nil {
		t.Fatal("expected error for missing dependency")
	}
}

func TestValidateTasksNilAction(t *testing.T) {
	tasks := []Task{
		{ID: "A"},
	}

	err := validateTasks(tasks)

	if err == nil {
		t.Fatal("expected error for nil Action")
	}
}

func TestValidateTasksSelfDependency(t *testing.T) {
	tasks := []Task{
		{
			ID:           "A",
			Dependencies: []string{"A"},
			Action:       func() error { return nil },
		},
	}

	err := validateTasks(tasks)

	if err == nil {
		t.Fatal("expected error for self-dependency")
	}
}

func TestValidateTasksDuplicateDependency(t *testing.T) {
	tasks := []Task{
		{
			ID:     "A",
			Action: func() error { return nil },
		},
		{
			ID:           "B",
			Dependencies: []string{"A", "A"},
			Action:       func() error { return nil },
		},
	}

	err := validateTasks(tasks)

	if err == nil {
		t.Fatal("expected error for duplicate dependency")
	}
}

func TestRunWorkflowSuccess(t *testing.T) {
	var aExecuted atomic.Bool
	var bExecuted atomic.Bool

	tasks := []Task{
		{
			ID: "A",
			Action: func() error {
				aExecuted.Store(true)
				return nil
			},
		},
		{
			ID:           "B",
			Dependencies: []string{"A"},
			Action: func() error {
				bExecuted.Store(true)
				return nil
			},
		},
	}

	err := RunWorkflow(tasks)

	if err != nil {
		t.Fatalf("expected successful workflow, got error: %v", err)
	}

	if !aExecuted.Load() || !bExecuted.Load() {
		t.Fatal("expected both tasks to execute")
	}
}

func TestRunWorkflowCycle(t *testing.T) {
	tasks := []Task{
		{
			ID:           "A",
			Dependencies: []string{"B"},
			Action:       func() error { return nil },
		},
		{
			ID:           "B",
			Dependencies: []string{"A"},
			Action:       func() error { return nil },
		},
	}

	err := RunWorkflow(tasks)

	if err == nil {
		t.Fatal("expected error for cyclic workflow")
	}
}

func TestRunWorkflowFailurePropagation(t *testing.T) {
	var dExecuted atomic.Bool
	var cExecuted atomic.Bool

	tasks := []Task{
		{
			ID:     "A",
			Action: func() error { return nil },
		},
		{
			ID:           "B",
			Dependencies: []string{"A"},
			Action:       func() error { return fmt.Errorf("B failed") },
		},
		{
			ID:           "C",
			Dependencies: []string{"A"},
			Action: func() error {
				cExecuted.Store(true)
				return nil
			},
		},
		{
			ID:           "D",
			Dependencies: []string{"B", "C"},
			Action: func() error {
				dExecuted.Store(true)
				return nil
			},
		},
	}

	err := RunWorkflow(tasks)
	if err == nil {
		t.Fatal("expected workflow error because B failed")
	}

	if !cExecuted.Load() {
		t.Fatal("C should execute even though B failed")
	}

	if dExecuted.Load() {
		t.Fatal("D should not execute because B failed")
	}
}
