package main

import (
	"github.com/Shagarbek/CheckingTask/CourseRegistry/CourseRegistry"
)

func main() {
	r := CourseRegistry.NewStudentRegistry()

	for {
		r.PrintMenu()
		choice := r.GetChoice()

		switch choice {
		case 1:
			r.AddStudentInteractive()
		case 2:
			r.EnrollCourseInteractive()
		case 3:
			r.RemoveCourseInteractive()
		case 4:
			r.ListStudentsInteractive()
		case 5:
			r.CourseStatsInteractive()
		case 0:
			return
		default:
			println("Invalid choice")
		}
	}
}
