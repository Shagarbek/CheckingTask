package CourseRegistry

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Student struct {
	ID      uint64
	Name    string
	Courses []string
}
type StudentRegistry struct {
	Students map[uint64]Student
}

func NewStudentRegistry() *StudentRegistry {
	return &StudentRegistry{
		Students: make(map[uint64]Student),
	}
}

func (r *StudentRegistry) AddStudent(s Student) error {
	if _, exists := r.Students[s.ID]; exists {
		return fmt.Errorf("student with ID %d already exists", s.ID)
	}
	r.Students[s.ID] = s
	return nil
}

func (r *StudentRegistry) EnrollCourse(id uint64, course string) error {
	student, exists := r.Students[id]
	if !exists {
		return fmt.Errorf("student not found")
	}
	for _, c := range student.Courses {
		if c == course {
			return fmt.Errorf("student already enrolled in %s", course)
		}
	}
	student.Courses = append(student.Courses, course)
	r.Students[id] = student
	return nil
}
func (r *StudentRegistry) RemoveCourse(id uint64, course string) error {
	student, exists := r.Students[id]
	if !exists {
		return fmt.Errorf("student not found")
	}
	newCourses := []string{}
	found := false
	for _, c := range student.Courses {
		if c == course {
			found = true
			continue
		}
		newCourses = append(newCourses, c)
	}
	if !found {
		return fmt.Errorf("course not found for student")
	}
	student.Courses = newCourses
	r.Students[id] = student
	return nil
}

func (r *StudentRegistry) ListStudents() []Student {
	list := []Student{}
	for _, s := range r.Students {
		list = append(list, s)
	}
	return list
}
func (r *StudentRegistry) CoursesCount() map[string]int {
	stats := make(map[string]int)
	for _, s := range r.Students {
		for _, c := range s.Courses {
			stats[c]++
		}
	}
	return stats
}
func (r *StudentRegistry) PrintMenu() {
	fmt.Println("\nCourse Registry Menu")
	fmt.Println("1. Add student")
	fmt.Println("2. Enroll course")
	fmt.Println("3. Remove course")
	fmt.Println("4. List students")
	fmt.Println("5. Course statistics")
	fmt.Println("0. Exit")
}

func (r *StudentRegistry) GetChoice() int {
	var choice int
	fmt.Print("Choose: ")
	fmt.Scanln(&choice)
	return choice
}

func (r *StudentRegistry) AddStudentInteractive() {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print("Enter student id: ")
	scanner.Scan()
	id, _ := strconv.ParseUint(strings.TrimSpace(scanner.Text()), 10, 64)

	fmt.Print("Enter student name: ")
	scanner.Scan()
	name := strings.TrimSpace(scanner.Text())

	err := r.AddStudent(Student{ID: id, Name: name, Courses: []string{}})
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Student added")
	}
}

func (r *StudentRegistry) EnrollCourseInteractive() {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print("Enter student id: ")
	scanner.Scan()
	id, _ := strconv.ParseUint(strings.TrimSpace(scanner.Text()), 10, 64)

	fmt.Print("Enter course name: ")
	scanner.Scan()
	course := strings.TrimSpace(scanner.Text())

	err := r.EnrollCourse(id, course)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Course enrolled!")
	}
}

func (r *StudentRegistry) RemoveCourseInteractive() {
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print("Enter student ID: ")
	scanner.Scan()
	id, _ := strconv.ParseUint(strings.TrimSpace(scanner.Text()), 10, 64)

	fmt.Print("Enter course name to remove: ")
	scanner.Scan()
	course := strings.TrimSpace(scanner.Text())

	err := r.RemoveCourse(id, course)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Course removed")
	}
}

func (r *StudentRegistry) ListStudentsInteractive() {
	students := r.ListStudents()
	if len(students) == 0 {
		fmt.Println("No students found.")
		return
	}
	for _, s := range students {
		fmt.Printf("ID: %d, Name: %s, Courses: %v\n", s.ID, s.Name, s.Courses)
	}
}

func (r *StudentRegistry) CourseStatsInteractive() {
	stats := r.CoursesCount()
	if len(stats) == 0 {
		fmt.Println("No courses found.")
		return
	}
	for course, count := range stats {
		fmt.Printf("%s: %d\n", course, count)
	}
}
