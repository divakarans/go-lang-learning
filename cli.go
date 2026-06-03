package main

import "fmt"

var tasks []string

func add() {
	var tsk string
	fmt.Println("Enter the tasks store: ")
	fmt.Scan(&tsk)
	tasks = append(tasks, tsk)
}

func view() {
	fmt.Println("The tasks to do")
	for _, task := range tasks {
		fmt.Println(task)
	}
}

func main() {

	for true {
		fmt.Println("------MENU------")
		fmt.Println("1. ADD Tasks")
		fmt.Println("2. View Tasks")
		fmt.Println("3. Exit")

		fmt.Println("Enter the choice : ")
		var choice int
		fmt.Scan(&choice)

		if choice == 1 {
			add()
		} else if choice == 2 {
			view()
		} else if choice == 3 {
			break
		}
	}
}
