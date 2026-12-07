package main

// -- IMPORT LIBRARIES -- //
import (

	// -- fyne -- //
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/widget"
	"fyne.io/fyne/v2/container"
	// -- general -- //
	"os"
	"io"
	"fmt"
	"bufio"
	"slices"
	"strings"
	"strconv"

)

// -- FUNCTIONS -- //
func read_tasks() ([]string, []int) {

	// -- Opening file, checking err and closing it at the end -- //
	file, err := os.OpenFile("tasks.md", os.O_RDWR|os.O_APPEND, 0644)
	if err != nil {
		fmt.Println("[+] Error while opening the file")
		return nil, nil
	}
	defer file.Close()

	// -- Setting the cursor at the begining of the file and start reading -- //
	file.Seek(0, io.SeekStart)
	var file_string string
	var marks_slice_string_read string
	// ^^ needs to read the 

	scanner := bufio.NewScanner(file)
	scanner.Scan()
	file_string = scanner.Text()
	scanner.Scan()
	marks_slice_string_read = scanner.Text()


	// -- Split the string into a slice separated words with ";" -- //
	tasks_slice := strings.Split(strings.TrimRight(file_string, ";"), ";")
	marks_slice_string := strings.Split(strings.TrimRight(marks_slice_string_read, ";"), ";")
	// -- converting marking string which was read into splited int -- //
	var marks_slice []int
	for _, i := range marks_slice_string {
		// -- actually converting the string to int `Atoi` -- //
		mark_int, err := strconv.Atoi(i)
		if err != nil {
			fmt.Println("Error while converting")
			continue
		}
		marks_slice = append(marks_slice, mark_int)
	}

	// -- return slice since it will be called like `x, y := read_tasks()` -- //
	return tasks_slice, marks_slice
}

func write_tasks(tasks_slice []string, marks_slice []int) {

	// -- open the file with permisons -- //
	file, err := os.OpenFile("tasks.md", os.O_TRUNC|os.O_RDWR|os.O_CREATE, 0644)
	if err != nil {
		fmt.Println("[+] Error while opening the file")
	}
	// -- close the file at the end -- //
	defer file.Close()

	// -- for loops for writing -- //
	for _, i := range tasks_slice {
		fmt.Fprintf(file, "%s;", i)
	}
	fmt.Fprintf(file, "\n")
	for _, i := range marks_slice {
		fmt.Fprintf(file, "%d;", i)
	}
}
// ^^ FUNCTIONS ^^ //

// -- main function -- //
func main() {

	// -- intilize app -- //
	app := app.NewWithID("jaylub.com")
	Window := app.NewWindow("To-Do Application") // --> title // 
	prefs := app.Preferences()

	// -- Text -- //
	label := widget.NewLabel("To-Do List")
	// ^^ Text ^^ //

	// -- Tasks -- //
	var tasks_slice []string
	var marks_slice []int
	tasks_slice, marks_slice = read_tasks()
	tasks := widget.NewList(
		func() int {
			return len(tasks_slice)
		},
		func() fyne.CanvasObject {
			return widget.NewLabel("Template")
		},
		func(id widget.ListItemID, task fyne.CanvasObject) {
			mark_string := strconv.Itoa(marks_slice[id])
			task.(*widget.Label).SetText(tasks_slice[id]+" "+mark_string)
		},

	)
	// ^^ NewList logic ^^ //
	var selected_task = prefs.StringWithFallback("task", "none")
	var selected_mark int = 0
	tasks.OnSelected = func(id widget.ListItemID) {
		selected_task = tasks_slice[id]
		selected_mark = marks_slice[id]
		prefs.SetString("task", selected_task)
		fmt.Printf("selected task --> %s\nmark --> %d", selected_task, selected_mark)
	}
	// ^^ on selected ^^ //
	// ^^ Tasks ^^ //

	// -- Entry -- //
	input := widget.NewEntry()
	input.SetPlaceHolder("Task name . . .")
	// ^^ Entry ^^ //
	

	// -- Buttons -- //
	btn_add := widget.NewButton("Add", func() {
		if input.Text != "" {
			fmt.Println("[+] Add --> "+input.Text)
			tasks_slice = append(tasks_slice, input.Text)
			marks_slice = append(marks_slice, 0)
			input.SetText("")
			prefs.SetString("task", "")
			tasks.Refresh()
			// -- WRITE FUNCTION -- //
			write_tasks(tasks_slice, marks_slice)
		}
	})
	btn_remove := widget.NewButton("Remove", func() {
		fmt.Println("[+] Remove --> "+selected_task)
			
		j := 0
		for _, i := range tasks_slice {
			if i == selected_task {
				tasks_slice = slices.Delete(tasks_slice, j, j+1)
				marks_slice = slices.Delete(marks_slice, j, j+1)
			}
			j++
		}
		prefs.SetString("task", "")
		tasks.Refresh()
		// -- WRITE FUNCTION -- //
		write_tasks(tasks_slice, marks_slice)
	})
	btn_mark := widget.NewButton("Mark Task", func() {
		fmt.Println("Mark "+selected_task)
	
		// -- change the state -- //
		var index int
		for _, temp := range tasks_slice {
			if temp == selected_task {
				break
			}
			index ++
		}

		if marks_slice[index] == 0 {
			marks_slice[index] = 1
			fmt.Println(selected_task+" changed to 1")
		} else {
			marks_slice[index] = 0
			fmt.Println(selected_task+" changed to 0")
		}
		tasks.Refresh()
		// -- actual switching the variable -- //

		// -- WRITE FUNCTION -- //
		write_tasks(tasks_slice, marks_slice)
	})
	btn_row := container.NewGridWithColumns(2, btn_add, btn_remove)
	// ^^ Buttons ^^ //

	interactive_ui := container.NewBorder(
		container.NewVBox(label, input, btn_row, btn_mark, widget.NewSeparator(),),
		nil,
		nil,
		nil,
		tasks,
	)

	Window.SetContent(interactive_ui)
	Window.ShowAndRun()

}
