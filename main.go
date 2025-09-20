package main

import (
	"bufio"
	"fmt"
	"os"
)

type Todo struct {
	ID   int
	Task string
	Done bool
}

var todos []Todo
var id = 1

func main() {
	for {
		fmt.Println("Todo List")
		fmt.Println("1. Tambah Todo")
		fmt.Println("2. Hapus Todo")
		fmt.Println("3. Tampilkan Todo")
		fmt.Println("4. Keluar")

		var pilihan int
		fmt.Print("Pilih menu: ")
		fmt.Scanln(&pilihan)

		switch pilihan {
		case 1:
			tambahTodo()
		case 2:
			hapusTodo()
		case 3:
			tampilkanTodo()
		case 4:
			os.Exit(0)
		default:
			fmt.Println("Pilihan tidak valid")
		}
	}
}

func tambahTodo() {
	lihat := bufio.NewScanner(os.Stdin)
	fmt.Print("Masukkan task: ")
	lihat.Scan()
	task := lihat.Text()

	todo := Todo{
		ID:   id,
		Task: task,
		Done: false,
	}

	todos = append(todos, todo)
	id++

	fmt.Println("Todo berhasil ditambahkan")
}

func hapusTodo() {
	if len(todos) == 0 {
		fmt.Println("Tidak ada todo")
		return
	}

	fmt.Println("Todo:")
	for i, todo := range todos {
		fmt.Printf("%d. %s\n", i+1, todo.Task)
	}

	var pilihan int
	fmt.Print("Pilih todo yang ingin dihapus: ")
	fmt.Scanln(&pilihan)

	if pilihan > 0 && pilihan <= len(todos) {
		todos = append(todos[:pilihan-1], todos[pilihan:]...)
		fmt.Println("Todo berhasil dihapus")
	} else {
		fmt.Println("Pilihan tidak valid")
	}
}

func tampilkanTodo() {
	if len(todos) == 0 {
		fmt.Println("Tidak ada todo")
		return
	}

	fmt.Println("Todo:")
	for _, todo := range todos {
		status := "Belum selesai"
		if todo.Done {
			status = "Selesai"
		}
		fmt.Printf("%d. %s (%s)\n", todo.ID, todo.Task, status)
	}
}
