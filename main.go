package main

import (
	"fmt"
	"log"
	"net/http"
)

var taskItems = []string{}

func main() {
	taskItems = addTask(taskItems, "Watch Go crash course.")
	taskItems = addTask(taskItems, "Watch a Go full course.")
	taskItems = addTask(taskItems, "Reward yourself with a donut.")

	http.HandleFunc("/hello", helloUser)
	http.HandleFunc("/tasks", showTasks)
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func addTask(taskItems []string, newTask string) []string {
	taskItems = append(taskItems, newTask)
	return taskItems
}

func helloUser(w http.ResponseWriter, r *http.Request) {
	greeting := "Hello user. Welcome to our Todo list App!"
	fmt.Fprintln(w, greeting)
}

func showTasks(w http.ResponseWriter, r *http.Request) {
	for i, taskItem := range taskItems {
		fmt.Fprintf(w, "%d. %s\n", i+1, taskItem)
	}
}
