package main // declaring the main package

import (
	"fmt"  // importing fmt package for formatted I/O
	"sync" // importing sync package for synchronization primitives
	"time"
)

type Task struct {
	ID string // unique identifier for the task
	// Dependencies mean tasks that MUST finish before this task can run.
	Dependencies []string     // list of task IDs that this task depends on
	Action       func() error // to define the action to be performed by the task. It is a function that returns an error.
}

type TaskResult struct {
	ID    string // the ID of the completed task
	Error error  // the error returned by the task's action (if any)
}

func markSkipped(startID string, adjList map[string][]string, states map[string]string) {
	queue := []string{startID} // initialize a queue with the starting task ID

	for len(queue) > 0 {
		current := queue[0] // get the first task ID from the queue
		queue = queue[1:]   // remove the first task ID from the queue

		for _, dependent := range adjList[current] { // iterate over tasks that depend on the current task
			if states[dependent] == "Pending" { // if the dependent task is still pending
				states[dependent] = "Skipped"    // mark the dependent task as skipped
				queue = append(queue, dependent) // add the dependent task to the queue for further processing
			}
		}
	}
}

func validateTasks(tasks []Task) error {
	if len(tasks) == 0 {
		return fmt.Errorf("invalid graph: no tasks provided")
	}

	taskMap := make(map[string]Task, len(tasks))
	// First pass: validate task fields and build the ID lookup.
	for _, t := range tasks {
		if t.ID == "" {
			return fmt.Errorf("invalid graph: task ID cannot be empty")
		}
		if _, exists := taskMap[t.ID]; exists {
			return fmt.Errorf("invalid graph: duplicate task ID %s", t.ID)
		}
		if t.Action == nil {
			return fmt.Errorf("invalid graph: task %s has nil Action", t.ID)
		}
		taskMap[t.ID] = t
	}

	// Second pass: validate dependencies after all task IDs are known.
	for _, t := range tasks {
		seen := make(map[string]bool, len(t.Dependencies))
		for _, dependency := range t.Dependencies {
			if dependency == t.ID {
				return fmt.Errorf("invalid graph: task %s cannot depend on itself", t.ID)
			}
			if seen[dependency] {
				return fmt.Errorf("invalid graph: duplicate dependency %s for task %s", dependency, t.ID)
			}
			seen[dependency] = true
			if _, exists := taskMap[dependency]; !exists {
				return fmt.Errorf("invalid graph: dependency %s does not exist", dependency)
			}
		}
	}
	return nil
}

func main() {
	// 1. Create tasks with dependencies
	// 	A → B → D
	//   ↘ C ↗
	tasks := []Task{
		Task{
			ID:           "A",
			Dependencies: []string{},
			Action: func() error {
				fmt.Println("Executing Task A") // action for task A
				time.Sleep(2 * time.Second)
				return nil // returning nil to indicate successful completion of the task
			},
		},
		Task{
			ID:           "B",
			Dependencies: []string{"A"},
			Action: func() error {
				fmt.Println("Executing Task B") // action for task B
				time.Sleep(2 * time.Second)
				// return nil
				return fmt.Errorf("task B failed")
			},
		},
		Task{
			ID:           "C",
			Dependencies: []string{"A"},
			Action: func() error {
				fmt.Println("Executing Task C") // action for task C
				time.Sleep(2 * time.Second)
				return nil
			},
		},
		Task{
			ID:           "D",
			Dependencies: []string{"B", "C"},
			Action: func() error {
				fmt.Println("Executing Task D") // action for task D
				time.Sleep(2 * time.Second)
				return nil
			},
		},
		Task{
			ID:           "E",
			Dependencies: []string{},
			Action: func() error {
				fmt.Println("Executing Task E") // action for task E
				time.Sleep(2 * time.Second)
				return nil
			},
		},
		Task{
			ID:           "F",
			Dependencies: []string{},
			Action: func() error {
				fmt.Println("Executing Task F") // action for task F
				time.Sleep(2 * time.Second)
				return nil
			},
		},
		Task{
			ID:           "G",
			Dependencies: []string{},
			Action: func() error {
				fmt.Println("Executing Task G") // action for task G
				time.Sleep(2 * time.Second)
				return nil
			},
		},
	}
	if err := RunWorkflow(tasks); err != nil {
		fmt.Println(err)
	}
}

func RunWorkflow(tasks []Task) error {
	if err := validateTasks(tasks); err != nil {
		return err
	}

	// 2. Create task map for easy access
	// make means initialize a new map
	// In this case, we are creating a new map to store tasks by their ID.
	// map[string]Task means that the keys of the map are strings (the task IDs) and the values are of type Task.
	// C++ equivalent: unordered_map<string,Task> taskMap

	// The taskMap will allow us to quickly look up a task by its ID, which is useful for checking dependencies and executing tasks in the correct order.
	taskMap := make(map[string]Task, len(tasks))
	for _, t := range tasks {
		taskMap[t.ID] = t
	}

	states := make(map[string]string) // to store the state of each task (e.g., "pending", "running", "completed")
	for _, t := range tasks {
		states[t.ID] = "Pending" // initializing the state of each task to "pending"
	}

	// 3. Topo Sort (kahn's)
	// using bfs -> indegree array, queue, result array
	// Dependencies mean tasks that MUST finish before this task can run.
	// eg:
	// Task{
	// ID: "B",
	// Dependencies: []string{"A"},
	// this means B depends on A (A->B)

	// forming adjacency list
	adjList := make(map[string][]string) // creating an adjacency list to represent the graph
	for _, t := range tasks {
		for _, dependency := range t.Dependencies {
			// Add t.ID to the list of tasks that depend on dependency. This means that if dependency is completed, t.ID can be executed next.
			adjList[dependency] = append(adjList[dependency], t.ID)
		}
	}

	// forming indegree array
	indegree := make(map[string]int) // creating a map to store the indegree of each task
	for _, t := range tasks {
		indegree[t.ID] = len(t.Dependencies) // the indegree of a task is the number of tasks it depends on
	}

	// queue for bfs
	queue := []string{} // creating a queue for storing tasks (task IDs) with indegree = 0
	for _, t := range tasks {
		if indegree[t.ID] == 0 {
			queue = append(queue, t.ID) // adding tasks with indegree 0 to the queue
		}
	}

	// result array
	result := []string{} // creating a slice to store the result of the topological sort

	// bfs
	for len(queue) > 0 {
		currentTaskID := queue[0] // get the first task ID from the queue
		queue = queue[1:]         // remove the first task ID from the queue

		result = append(result, currentTaskID) // add the current task ID to the result

		for _, dependentTaskID := range adjList[currentTaskID] { // iterate over tasks that depend on the current task
			indegree[dependentTaskID]-- // decrement the indegree of the dependent task

			if indegree[dependentTaskID] == 0 {
				queue = append(queue, dependentTaskID)
			}
		}
	}
	if len(result) != len(tasks) {
		return fmt.Errorf("invalid graph: cycle detected")
	}

	// 4. creating a fresh map to track unfinished dependencies
	remainingDeps := make(map[string]int) // creating a map to track the number of unfinished dependencies for each task
	for _, t := range tasks {
		remainingDeps[t.ID] = len(t.Dependencies) // initializing the remaining dependencies for each task
	}

	// 5. Find tasks that are ready to execute (i.e., tasks with no remaining dependencies)
	readyQueue := []string{} // creating a queue

	for _, t := range tasks {
		if remainingDeps[t.ID] == 0 {
			readyQueue = append(readyQueue, t.ID) // adding tasks with no remaining dependencies to the ready queue
		}
	}

	fmt.Println("Initially ready tasks: ", readyQueue)

	maxWorkers := 2 // maximum number of concurrent workers
	running := 0    // counter to track the number of currently running tasks

	completed := make(chan TaskResult, maxWorkers) // creating a buffered channel to receive completed task IDs

	// 6. Execute intially ready tasks concurrently

	completedCount := 0 // counter to track the number of completed tasks
	// stop when completedCount == len(tasks)

	var wg sync.WaitGroup // creating a WaitGroup to wait for all goroutines to finish

	// Why two loops?
	// - Inner loop: launches all currently ready tasks.
	// - Outer loop: keeps the scheduler alive until every non-failed task has completed
	failed := false // flag to indicate if any task has failed
	for (completedCount < len(tasks) && !failed) || running > 0 {
		for len(readyQueue) > 0 && running < maxWorkers {
			id := readyQueue[0]         // get the first task ID from the ready queue
			readyQueue = readyQueue[1:] // remove the first task ID from the ready queue

			wg.Add(1) // increment the WaitGroup counter
			running++ // increment the running task counter

			states[id] = "Running" // update the state of the task to "running"
			go func(taskID string) {
				defer wg.Done() // decrement the WaitGroup counter when the goroutine completes

				err := taskMap[taskID].Action() // execute the task's action

				// Send the completed task ID and any error to the channel
				completed <- TaskResult{
					ID:    taskID,
					Error: err,
				}
			}(id)
		}

		result := <-completed // wait for a task to complete and receive its result from the channel
		running--             // decrement the running task counter

		if result.Error != nil {
			states[result.ID] = "Failed"
			fmt.Println("Task failed:", result.ID, result.Error)
			failed = true
			markSkipped(result.ID, adjList, states) // mark all dependent tasks as skipped
		} else {
			states[result.ID] = "Success"
			completedCount++ // increment the completed task counter
			fmt.Println("Task completed:", result.ID)

			if !failed {
				for _, dependentTaskID := range adjList[result.ID] { // iterate over tasks that depend on the completed task
					remainingDeps[dependentTaskID]-- // decrement the remaining dependencies for the dependent task

					if remainingDeps[dependentTaskID] == 0 {
						readyQueue = append(readyQueue, dependentTaskID) // add the dependent task to the ready queue if it has no remaining dependencies
					}
				}
			}
		}
		// B remaining dependencies: 0
		// C remaining dependencies: 0
	}
	wg.Wait() // wait for all goroutines to finish

	if failed {
		for _, t := range tasks {
			if states[t.ID] == "Pending" {
				states[t.ID] = "Cancelled"
			}
		}
	}
	fmt.Println("Final task states: ", states)

	// A WaitGroup tells us when all goroutines are done. But we need something that tells the main scheduler which task just finished.
	// That's what a channel will do.
	if failed {
		return fmt.Errorf("workflow execution failed")
	}

	return nil
}
